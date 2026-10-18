/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

//go:build demo

package app

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"renop/internal/config"
	"renop/internal/core"
)

func TestDemoIncludedWithDemoBuildTag(t *testing.T) {
	opts, err := ParseOptions([]string{"--demo", "--demo-temp"})
	require.NoError(t, err)
	require.True(t, opts.Demo)
	require.True(t, opts.DemoTemporary)

	_, err = ParseOptions([]string{"--demo-temp"})
	require.Error(t, err)

	var helpOut bytes.Buffer
	handled, err := handleCLICommand([]string{"--help"}, nil, &helpOut)
	require.NoError(t, err)
	require.True(t, handled)
	require.Contains(t, helpOut.String(), "--demo")
	require.Contains(t, helpOut.String(), "--demo-temp")

	state := core.NewAppState()
	cfg := config.DefaultConfig()
	state.Inner.Config.Store(cfg)
	httpApp := newHTTPApp(state, cfg)
	mountDemoHandler(httpApp, state)

	resp, err := httpApp.Test(httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
}
