/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package containerpublish

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"renop/pkg/automation/network"
	"slices"
	"strings"
	"time"

	"github.com/MoeForge/moego/base64"
	"github.com/goccy/go-json"
)

var (
	ociComponentPattern = regexp.MustCompile(`^[a-z0-9_-]+$`)
	ociUsernamePattern  = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,64}$`)
)

func invoke[T any](method, path, token string, body T, base *url.URL, client *http.Client) (int, []byte, error) {
	var reqBody io.Reader
	var bodyNil = reflect.ValueOf(&body).Elem().IsZero()
	if !bodyNil {
		encoded, err := json.MarshalOf(body)
		if err != nil {
			return 0, nil, err
		}
		reqBody = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, base.String()+path, reqBody)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if !bodyNil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	content, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if err != nil {
		return 0, nil, err
	}
	if len(content) > 65536 {
		return 0, nil, errors.New("Registry control response exceeds 64 KiB")
	}
	return resp.StatusCode, content, nil
}

func Run(args []string) error {
	fs := flag.NewFlagSet("prepare-container", flag.ContinueOnError)
	baseURLFlag := fs.String("base-url", "https://mvnc.pkg.one", "Registry base URL")
	BaseUrlFlag := fs.String("BaseUrl", "", "Alias for base-url")
	repoFlag := fs.String("repository", "oci", "Container repository name")
	RepositoryFlag := fs.String("Repository", "", "Alias for repository")
	imageFlag := fs.String("image", "renop", "Container image name")
	ImageFlag := fs.String("Image", "", "Alias for image")
	outputFileFlag := fs.String("output-file", os.Getenv("GITHUB_OUTPUT"), "GitHub Actions output file")
	OutputFileFlag := fs.String("OutputFile", "", "Alias for output-file")
	if err := fs.Parse(args); err != nil {
		return err
	}

	baseURLStr := *baseURLFlag
	if *BaseUrlFlag != "" {
		baseURLStr = *BaseUrlFlag
	}
	repository := *repoFlag
	if *RepositoryFlag != "" {
		repository = *RepositoryFlag
	}
	image := *imageFlag
	if *ImageFlag != "" {
		image = *ImageFlag
	}
	outputFile := *outputFileFlag
	if *OutputFileFlag != "" {
		outputFile = *OutputFileFlag
	}

	token := strings.TrimSpace(os.Getenv("RENOP_PUBLISH_TOKEN"))
	if token == "" {
		return errors.New("RENOP_PUBLISH_TOKEN is not set")
	}
	if !ociComponentPattern.MatchString(repository) || !ociComponentPattern.MatchString(image) {
		return errors.New("Container publication requires single-component repository and image names")
	}
	base, err := url.Parse(strings.TrimRight(baseURLStr, "/"))
	if err != nil || base.Host == "" {
		return fmt.Errorf("invalid registry base URL: %s", baseURLStr)
	}
	if base.User != nil || base.RawQuery != "" || base.Fragment != "" || base.Path != "" {
		return errors.New("Registry base URL must be an origin without user info, path, query, or fragment")
	}
	if base.Scheme != "https" && !(base.Scheme == "http" && network.IsLoopbackHost(base.Hostname())) {
		return errors.New("Registry credentials require HTTPS")
	}

	client := network.NewNoRedirectClient(30 * time.Second)

	imagePath := fmt.Sprintf("/api/docker/repositories/%s/images/%s", repository, image)
	status, _, err := invoke[any](http.MethodGet, imagePath, token, nil, base, client)
	if err != nil {
		return err
	}
	if status == http.StatusNotFound {
		createStatus, _, err := invoke(http.MethodPost, fmt.Sprintf("/api/docker/repositories/%s/images", repository), token, map[string]any{
			"image":   image,
			"private": false,
		}, base, client)
		if err != nil {
			return err
		}
		if createStatus == http.StatusAccepted {
			return errors.New("Container image creation is pending review; approve it before publishing")
		}
		if createStatus != http.StatusOK && createStatus != http.StatusCreated && createStatus != http.StatusConflict {
			return fmt.Errorf("Container image creation returned HTTP %d", createStatus)
		}
		status, _, err = invoke[any](http.MethodGet, imagePath, token, nil, base, client)
		if err != nil {
			return err
		}
	}
	if status != http.StatusOK {
		return fmt.Errorf("Container image lookup returned HTTP %d", status)
	}

	scope := url.QueryEscape(fmt.Sprintf("repository:%s/%s:pull,push", repository, image))
	grantStatus, grantBody, err := invoke[any](http.MethodGet, fmt.Sprintf("/v2/token?service=%s&scope=%s", base.Host, scope),
		token, nil, base, client)
	if err != nil {
		return err
	}
	if grantStatus != http.StatusOK {
		return fmt.Errorf("Registry token request returned HTTP %d", grantStatus)
	}

	var tokenResp struct {
		Token string `json:"token"`
	}
	if err := json.UnmarshalOf(grantBody, &tokenResp); err != nil {
		return fmt.Errorf("decode registry token response: %w", err)
	}
	parts := strings.Split(tokenResp.Token, ".")
	if len(parts) != 3 {
		return errors.New("Registry returned an invalid token")
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return errors.New("Registry returned an invalid token")
	}
	var claims struct {
		Sub    string `json:"sub"`
		Access []struct {
			Type    string   `json:"type"`
			Name    string   `json:"name"`
			Actions []string `json:"actions"`
		} `json:"access"`
	}
	if err := json.UnmarshalOf(payloadBytes, &claims); err != nil {
		return errors.New("Registry returned an invalid token")
	}
	if !ociUsernamePattern.MatchString(claims.Sub) || claims.Sub == "guest" {
		return errors.New("Registry did not authenticate the publishing account")
	}
	var matchedActions []string
	matchCount := 0
	targetRepoName := repository + "/" + image
	for _, entry := range claims.Access {
		if entry.Type == "repository" && entry.Name == targetRepoName {
			matchCount++
			matchedActions = entry.Actions
		}
	}
	if matchCount != 1 || !slices.Contains(matchedActions, "push") || !slices.Contains(matchedActions, "pull") {
		return errors.New("The existing API token does not have pull and push access to the container image")
	}
	if strings.TrimSpace(outputFile) != "" {
		f, err := os.OpenFile(outputFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		_, writeErr := fmt.Fprintf(f, "username=%s\n", claims.Sub)
		if err := errors.Join(writeErr, f.Close()); err != nil {
			return err
		}
	}
	fmt.Printf("Container publication is ready for %s/%s/%s\n", base.Host, repository, image)
	return nil
}
