/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package docker

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/service/ticket/tickettest"
	"renop/pkg/id"
)

func TestManifestReferencesRejectedBeforeQuotaAndReview(t *testing.T) {
	for _, reviewRequired := range []bool{false, true} {
		for _, scenario := range []string{"missing", "unlinked", "missing storage", "missing record", "declared size", "stored size", "recorded size", "missing layer"} {
			t.Run(scenario+map[bool]string{false: "/direct", true: "/review"}[reviewRequired], func(t *testing.T) {
				app, state, genericStore := setupTestDockerApp(t)
				store := genericStore.(*memoryDockerStore)
				createTestDockerImage(t, state, "docker-local", "reference-app", false)
				createTestDockerImage(t, state, "docker-local", "private-source", true)
				configImage := "reference-app"
				if scenario == "unlinked" {
					configImage = "private-source"
				}
				configDescriptor := dockerTestConfig(t, state, store, "docker-local", configImage)
				manifest := ManifestSchema2{SchemaVersion: 2, MediaType: MediaTypeDockerManifest2, Config: configDescriptor, Layers: []Descriptor{}}
				switch scenario {
				case "missing":
					manifest.Config.Digest = CalculateDigest([]byte("missing"))
				case "missing storage":
					delete(store.blobs, "docker-local/"+configDescriptor.Digest)
				case "missing record":
					_, err := state.GetDB().(*database.DB).Exec(`DELETE FROM docker_blobs WHERE repository = ? AND digest = ?`, "docker-local", configDescriptor.Digest)
					require.NoError(t, err)
				case "declared size":
					manifest.Config.Size++
				case "stored size":
					store.blobs["docker-local/"+configDescriptor.Digest] = []byte("longer")
				case "recorded size":
					_, err := state.GetDB().(*database.DB).Exec(`UPDATE docker_blobs SET size = ? WHERE repository = ? AND digest = ?`, configDescriptor.Size+1, "docker-local", configDescriptor.Digest)
					require.NoError(t, err)
				case "missing layer":
					manifest.Layers = []Descriptor{{MediaType: "application/vnd.oci.image.layer.v1.tar", Digest: CalculateDigest([]byte("missing layer")), Size: 13}}
				}
				next := state.Inner.Config.Load().DeepCopy()
				next.PublicationQuota = config.PublicationQuotaConfig{FileLimit: 1, ByteLimit: 1 << 20, PublicationLimit: 10, Period: core.PublicationQuotaPeriodMonth}
				if reviewRequired {
					next.Maven.Repositories["docker-local"].PublicationReview = config.PublicationReviewEveryVersion
				}
				state.Inner.Config.Store(next)
				body, err := json.MarshalOf(manifest)
				require.NoError(t, err)
				request := httptest.NewRequest(http.MethodPut, "/v2/docker-local/reference-app/manifests/latest", bytes.NewReader(body))
				request.SetBasicAuth("admin", "admin-secret-token")
				request.Header.Set(fiber.HeaderContentType, MediaTypeDockerManifest2)
				response, err := app.Test(request)
				require.NoError(t, err)
				defer response.Body.Close()
				require.Equal(t, http.StatusBadRequest, response.StatusCode)
				var failure ErrorResponse
				require.NoError(t, json.NewDecoder(response.Body).Decode(&failure))
				require.Len(t, failure.Errors, 1)
				if scenario == "declared size" || scenario == "recorded size" || scenario == "stored size" {
					require.Equal(t, "MANIFEST_INVALID", failure.Errors[0].Code)
				} else {
					require.Equal(t, "MANIFEST_BLOB_UNKNOWN", failure.Errors[0].Code)
				}
				require.Empty(t, store.manifests)
				tasks, err := state.GetDB().ListPublicationReviews("docker-local", core.ReviewResourceDockerImage, "reference-app")
				require.NoError(t, err)
				require.Empty(t, tasks)
			})
		}
	}
}

func dockerReferenceManifest[T any](t *testing.T, state *core.AppState, store Store, imageName string, contents T, mediaType string) Descriptor {
	t.Helper()
	raw, err := json.MarshalOf(contents)
	require.NoError(t, err)
	parsed, err := ParseManifest(raw, mediaType)
	require.NoError(t, err)
	require.NoError(t, store.PutManifest(state, "docker-local", imageName, parsed.Digest, raw))
	require.NoError(t, state.GetDB().PutDockerManifest(&core.DockerManifest{
		Repository: "docker-local", ImageName: imageName, Digest: parsed.Digest, MediaType: parsed.MediaType,
		Size: parsed.Size, ConfigDigest: parsed.ConfigDigest, BlobDigests: referencedBlobDigests(parsed), RawJSON: raw,
	}, "", "admin"))
	return Descriptor{MediaType: parsed.MediaType, Size: parsed.Size, Digest: parsed.Digest}
}

func TestManifestIndexReferences(t *testing.T) {
	for _, scenario := range []string{"valid", "empty", "missing", "other image", "size", "media type", "missing storage", "missing record", "corrupt content", "missing child blob", "nested", "nested missing", "duplicate", "conflicting duplicate"} {
		t.Run(scenario, func(t *testing.T) {
			app, state, genericStore := setupTestDockerApp(t)
			store := genericStore.(*memoryDockerStore)
			createTestDockerImage(t, state, "docker-local", "index-app", false)
			createTestDockerImage(t, state, "docker-local", "private-source", true)
			childImage := "index-app"
			if scenario == "other image" {
				childImage = "private-source"
			}
			configDescriptor := dockerTestConfig(t, state, store, "docker-local", childImage)
			child := dockerReferenceManifest(t, state, store, childImage, ManifestSchema2{
				SchemaVersion: 2, MediaType: MediaTypeDockerManifest2, Config: configDescriptor, Layers: []Descriptor{},
			}, MediaTypeDockerManifest2)
			index := ManifestIndex{SchemaVersion: 2, MediaType: MediaTypeOCIIndex1, Manifests: []Descriptor{child}}
			switch scenario {
			case "empty":
				index.Manifests = []Descriptor{}
			case "missing":
				index.Manifests[0].Digest = CalculateDigest([]byte("absent"))
			case "size":
				index.Manifests[0].Size++
			case "media type":
				index.Manifests[0].MediaType = MediaTypeOCIManifest1
			case "missing storage":
				delete(store.manifests, "docker-local/index-app/"+child.Digest)
			case "missing record":
				_, err := state.GetDB().(*database.DB).Exec(`DELETE FROM docker_manifests WHERE repository = ? AND image_name = ? AND digest = ?`, "docker-local", "index-app", child.Digest)
				require.NoError(t, err)
			case "corrupt content":
				store.manifests["docker-local/index-app/"+child.Digest][0] = '['
			case "missing child blob":
				delete(store.blobs, "docker-local/"+configDescriptor.Digest)
			case "nested", "nested missing":
				if scenario == "nested missing" {
					index.Manifests[0].Digest = CalculateDigest([]byte("absent"))
				}
				nested := dockerReferenceManifest(t, state, store, "index-app", index, MediaTypeOCIIndex1)
				index.Manifests = []Descriptor{nested}
			case "duplicate", "conflicting duplicate":
				index.Manifests = append(index.Manifests, child)
				if scenario == "conflicting duplicate" {
					index.Manifests[1].Size++
				}
			}
			body, err := json.MarshalOf(index)
			require.NoError(t, err)
			request := httptest.NewRequest(http.MethodPut, "/v2/docker-local/index-app/manifests/latest", bytes.NewReader(body))
			request.SetBasicAuth("admin", "admin-secret-token")
			request.Header.Set(fiber.HeaderContentType, MediaTypeOCIIndex1)
			response, err := app.Test(request)
			require.NoError(t, err)
			defer response.Body.Close()
			valid := scenario == "valid" || scenario == "empty" || scenario == "nested" || scenario == "duplicate"
			if valid {
				require.Equal(t, http.StatusCreated, response.StatusCode)
			} else {
				require.Equal(t, http.StatusBadRequest, response.StatusCode)
				_, installed, err := store.OpenManifest("docker-local", "index-app", CalculateDigest(body))
				require.NoError(t, err)
				require.False(t, installed)
			}
		})
	}
}

func TestReviewedIndexRechecksReferenceLiveness(t *testing.T) {
	_, state, genericStore := setupTestDockerApp(t)
	store := genericStore.(*memoryDockerStore)
	createTestDockerImage(t, state, "docker-local", "review-index", false)
	configDescriptor := dockerTestConfig(t, state, store, "docker-local", "review-index")
	child := dockerReferenceManifest(t, state, store, "review-index", ManifestSchema2{
		SchemaVersion: 2, MediaType: MediaTypeDockerManifest2, Config: configDescriptor, Layers: []Descriptor{},
	}, MediaTypeDockerManifest2)
	index, err := json.MarshalOf(ManifestIndex{SchemaVersion: 2, MediaType: MediaTypeOCIIndex1, Manifests: []Descriptor{child}})
	require.NoError(t, err)
	parsed, err := ParseManifest(index, MediaTypeOCIIndex1)
	require.NoError(t, err)
	repo := state.Inner.Config.Load().Maven.Repositories["docker-local"]
	repo.PublicationReview = config.PublicationReviewEveryVersion
	review, err := QueuePublicationReview(state, repo, "review-index", "latest", parsed, "admin", true, 1)
	require.NoError(t, err)
	task, err := state.GetDB().GetReviewTask(review.TaskID)
	require.NoError(t, err)
	require.NoError(t, state.GetDB().SaveToken(&core.AccessToken{Name: "moderator", Permissions: []string{"base", "canmoderate:docker-local"}}))
	task = tickettest.ClaimTicket(t, state.GetDB(), task, "moderator")
	original := store.blobs["docker-local/"+configDescriptor.Digest]
	delete(store.blobs, "docker-local/"+configDescriptor.Digest)
	_, err = ApprovePublicationReview(state, task, store, "moderator", task.UpdatedAt+core.PublicationReviewSettleMillis+1)
	require.ErrorIs(t, err, core.ErrReviewResourceConflict)
	pending, err := state.GetDB().GetReviewTask(task.ID)
	require.NoError(t, err)
	require.Equal(t, core.ReviewStatusPending, pending.Status)
	_, installed, err := store.OpenManifest("docker-local", "review-index", parsed.Digest)
	require.NoError(t, err)
	require.False(t, installed)
	store.blobs["docker-local/"+configDescriptor.Digest] = original
	approved, err := ApprovePublicationReview(state, pending, store, "moderator", pending.UpdatedAt+core.PublicationReviewSettleMillis+1)
	require.NoError(t, err)
	require.Equal(t, core.ReviewStatusApproved, approved.Status)
}

func TestManifestSubjectMayBeAbsentAndOpaqueConfigAccepted(t *testing.T) {
	app, state, store := setupTestDockerApp(t)
	createTestDockerImage(t, state, "docker-local", "artifact-app", false)
	configDescriptor := dockerTestConfig(t, state, store, "docker-local", "artifact-app")
	configDescriptor.MediaType = "application/vnd.example.artifact.config"
	body, err := json.MarshalOf(map[string]any{
		"schemaVersion": 2, "mediaType": MediaTypeOCIManifest1, "config": configDescriptor, "layers": []Descriptor{},
		"subject": Descriptor{MediaType: MediaTypeOCIManifest1, Size: 100, Digest: CalculateDigest([]byte("absent subject"))},
	})
	require.NoError(t, err)
	request := httptest.NewRequest(http.MethodPut, "/v2/docker-local/artifact-app/manifests/latest", bytes.NewReader(body))
	request.SetBasicAuth("admin", "admin-secret-token")
	request.Header.Set(fiber.HeaderContentType, MediaTypeOCIManifest1)
	response, err := app.Test(request)
	require.NoError(t, err)
	defer response.Body.Close()
	require.Equal(t, http.StatusCreated, response.StatusCode)
}

func TestManifestReferenceWorkBudgets(t *testing.T) {
	_, state, store := setupTestDockerApp(t)
	createTestDockerImage(t, state, "docker-local", "budget-app", false)
	configDescriptor := dockerTestConfig(t, state, store, "docker-local", "budget-app")
	child := dockerReferenceManifest(t, state, store, "budget-app", ManifestSchema2{
		SchemaVersion: 2, MediaType: MediaTypeDockerManifest2, Config: configDescriptor, Layers: []Descriptor{},
	}, MediaTypeDockerManifest2)
	validatorFor := func(references int, remaining int64) *manifestReferenceValidator {
		return &manifestReferenceValidator{state: state, store: store, repository: "docker-local", imageName: "budget-app",
			references: references, remaining: remaining, blobs: make(map[string]int64), manifests: make(map[string]*ParsedManifest)}
	}
	require.ErrorIs(t, validatorFor(0, maxManifestReferenceBytes).validateBlob(configDescriptor.Digest, configDescriptor.Size), errManifestReferenceInvalid)
	require.ErrorIs(t, validatorFor(maxManifestReferences, child.Size-1).validateManifest(child, 1), errManifestReferenceInvalid)
	require.ErrorIs(t, validatorFor(maxManifestReferences, maxManifestReferenceBytes).validateManifest(child, maxManifestReferenceDepth+1), errManifestReferenceInvalid)
	require.NoError(t, validatorFor(maxManifestReferences, child.Size).validateManifest(child, maxManifestReferenceDepth))
	index := &ParsedManifest{IsIndex: true, Manifests: []Descriptor{child, child}}
	require.NoError(t, validatorFor(2, child.Size).validate(index, 0))
	require.ErrorIs(t, validatorFor(1, child.Size).validate(index, 0), errManifestReferenceInvalid)
	duplicateBlobs := &ParsedManifest{ConfigDigest: configDescriptor.Digest, ConfigSize: configDescriptor.Size, Layers: []Descriptor{configDescriptor}}
	require.NoError(t, validatorFor(1, maxManifestReferenceBytes).validate(duplicateBlobs, 0))
}

func TestCrossStorageRepositoryMountFallsBackUntilBlobExists(t *testing.T) {
	for _, targetStored := range []bool{false, true} {
		t.Run(map[bool]string{false: "upload fallback", true: "existing target"}[targetStored], func(t *testing.T) {
			app, state, store := setupTestDockerApp(t)
			next := state.Inner.Config.Load().DeepCopy()
			destination := *next.Maven.Repositories["docker-local"]
			destination.Name = "docker-second"
			next.Maven.Repositories[destination.Name] = &destination
			state.Inner.Config.Store(next)
			createTestDockerImage(t, state, "docker-local", "mount-source", false)
			createTestDockerImage(t, state, "docker-second", "mount-target", false)
			configDescriptor := dockerTestConfig(t, state, store, "docker-local", "mount-source")
			if targetStored {
				staged, err := store.StageBlob("docker-second", "existing-target")
				require.NoError(t, err)
				_, err = staged.Write([]byte("{}"))
				require.NoError(t, err)
				require.NoError(t, staged.Close())
				_, err = store.CommitBlob(state, "docker-second", "existing-target", configDescriptor.Digest)
				require.NoError(t, err)
			}
			request := httptest.NewRequest(http.MethodPost, "/v2/docker-second/mount-target/blobs/uploads/?mount="+configDescriptor.Digest+"&from=docker-local/mount-source", nil)
			request.SetBasicAuth("admin", "admin-secret-token")
			response, err := app.Test(request)
			require.NoError(t, err)
			defer response.Body.Close()
			recorded, _, err := state.GetDB().HasDockerBlob("docker-second", configDescriptor.Digest)
			require.NoError(t, err)
			linked, err := state.GetDB().DockerImageReferencesBlob("docker-second", "mount-target", configDescriptor.Digest)
			require.NoError(t, err)
			if targetStored {
				require.Equal(t, http.StatusCreated, response.StatusCode)
				require.True(t, recorded)
				require.True(t, linked)
			} else {
				require.Equal(t, http.StatusAccepted, response.StatusCode)
				require.False(t, recorded)
				require.False(t, linked)
				uploadID := response.Header.Get(DockerUploadUUID)
				require.NotEmpty(t, uploadID)
				complete := httptest.NewRequest(http.MethodPut, "/v2/docker-second/mount-target/blobs/uploads/"+uploadID+"?digest="+configDescriptor.Digest, bytes.NewReader([]byte("{}")))
				complete.SetBasicAuth("admin", "admin-secret-token")
				completed, err := app.Test(complete)
				require.NoError(t, err)
				require.Equal(t, http.StatusCreated, completed.StatusCode)
				require.NoError(t, completed.Body.Close())
			}
			manifest, err := json.MarshalOf(ManifestSchema2{SchemaVersion: 2, MediaType: MediaTypeDockerManifest2, Config: configDescriptor, Layers: []Descriptor{}})
			require.NoError(t, err)
			publish := httptest.NewRequest(http.MethodPut, "/v2/docker-second/mount-target/manifests/latest", bytes.NewReader(manifest))
			publish.SetBasicAuth("admin", "admin-secret-token")
			publish.Header.Set(fiber.HeaderContentType, MediaTypeDockerManifest2)
			published, err := app.Test(publish)
			require.NoError(t, err)
			require.Equal(t, http.StatusCreated, published.StatusCode)
			require.NoError(t, published.Body.Close())
		})
	}
}

func TestMountRequiresSourceCredentialReadAuthority(t *testing.T) {
	for _, scenario := range []string{"basic publish only", "basic wrong read target", "bearer publish only", "bearer wrong read target", "bearer target only", "basic full", "bearer full"} {
		t.Run(scenario, func(t *testing.T) {
			app, state, store := setupTestDockerApp(t)
			createTestDockerImage(t, state, "docker-local", "auth-source", true)
			createTestDockerImage(t, state, "docker-local", "auth-target", false)
			configDescriptor := dockerTestConfig(t, state, store, "docker-local", "auth-source")
			secret, err := core.GenerateAPITokenSecret()
			require.NoError(t, err)
			scopes := []string{core.APITokenScopeRepositoryPublish}
			targets := map[string][]string{core.APITokenScopeRepositoryPublish: {"docker-local"}}
			if scenario == "basic full" || scenario == "bearer full" || scenario == "basic wrong read target" || scenario == "bearer wrong read target" {
				scopes = append(scopes, core.APITokenScopeRepositoryRead)
				targets[core.APITokenScopeRepositoryRead] = []string{"docker-local"}
				if scenario == "basic wrong read target" || scenario == "bearer wrong read target" {
					targets[core.APITokenScopeRepositoryRead] = []string{"other"}
				}
			}
			require.NoError(t, state.GetDB().CreateAPIToken("admin", &core.APIToken{ID: id.New(), Name: scenario, Scopes: scopes, Targets: targets, CreatedAt: time.Now().UnixMilli()}, core.HashAPITokenSecret(secret)))
			request := httptest.NewRequest(http.MethodPost, "/v2/docker-local/auth-target/blobs/uploads/?mount="+configDescriptor.Digest+"&from=docker-local/auth-source", nil)
			if scenario == "basic publish only" || scenario == "basic wrong read target" || scenario == "basic full" {
				request.SetBasicAuth("admin", secret)
			} else {
				var bearer string
				if scenario == "bearer target only" {
					bearer, err = GenerateDockerToken(state.GetDockerSecret(), "admin", "example.com", []AccessEntry{{Type: "repository", Name: "docker-local/auth-target", Actions: []string{"push"}}}, time.Hour)
					require.NoError(t, err)
				} else {
					tokenRequest := httptest.NewRequest(http.MethodGet, "/v2/token?service=example.com&scope=repository:docker-local/auth-source:pull&scope=repository:docker-local/auth-target:push", nil)
					tokenRequest.SetBasicAuth("admin", secret)
					tokenResponse, err := app.Test(tokenRequest)
					require.NoError(t, err)
					require.Equal(t, http.StatusOK, tokenResponse.StatusCode)
					var issued TokenResponse
					require.NoError(t, json.NewDecoder(tokenResponse.Body).Decode(&issued))
					require.NoError(t, tokenResponse.Body.Close())
					bearer = issued.Token
				}
				request.Header.Set(fiber.HeaderAuthorization, "Bearer "+bearer)
			}
			response, err := app.Test(request)
			require.NoError(t, err)
			defer response.Body.Close()
			allowed := scenario == "basic full" || scenario == "bearer full"
			if allowed {
				require.Equal(t, http.StatusCreated, response.StatusCode)
			} else {
				require.Equal(t, http.StatusAccepted, response.StatusCode)
				require.NotEmpty(t, response.Header.Get(DockerUploadUUID))
			}
			linked, err := state.GetDB().DockerImageReferencesBlob("docker-local", "auth-target", configDescriptor.Digest)
			require.NoError(t, err)
			require.Equal(t, allowed, linked)
		})
	}
}
