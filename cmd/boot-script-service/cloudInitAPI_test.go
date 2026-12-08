// SPDX-FileCopyrightText: Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC
// SPDX-License-Identifier: MIT

package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/openchami/bss/pkg/bssTypes"
	yaml "gopkg.in/yaml.v3"
)

func TestUserDataGetAPIEmitsSemanticYAML(t *testing.T) {
	useKnownBootNode(t)

	expected := map[string]interface{}{
		"local-hostname": "x0c0s1b0n0",
		"package_update": true,
		"runcmd": []interface{}{
			"echo configured",
		},
		"write_files": []interface{}{
			map[string]interface{}{
				"content": "configured by BSS\\n",
				"path":    "/etc/bss.conf",
			},
		},
	}
	if err, _ := Store(bssTypes.BootParams{
		Hosts: []string{"x0c0s1b0n0"},
		CloudInit: bssTypes.CloudInit{
			UserData: expected,
		},
	}); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/boot/v1/user-data", nil)
	req.RemoteAddr = "192.0.2.10:12345"
	resp := httptest.NewRecorder()
	userDataGetAPI(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusOK)
	}
	if contentType := resp.Header().Get("Content-Type"); contentType != "text/yaml" {
		t.Fatalf("Content-Type = %q, want %q", contentType, "text/yaml")
	}
	const cloudConfigPrefix = "#cloud-config\n"
	body := resp.Body.String()
	if !strings.HasPrefix(body, cloudConfigPrefix) {
		t.Fatalf("response does not start with %q: %q", cloudConfigPrefix, body)
	}

	var actual map[string]interface{}
	if err := yaml.Unmarshal([]byte(strings.TrimPrefix(body, cloudConfigPrefix)), &actual); err != nil {
		t.Fatalf("unmarshal user-data YAML: %v", err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("decoded user-data = %#v, want %#v", actual, expected)
	}
}
