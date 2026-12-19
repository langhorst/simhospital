// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package runner

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSetupAuthenticatedEndpointsRouting(t *testing.T) {
	const key = "secret"
	h := &Hospital{
		dashboardURI:           "simulated-hospital",
		authenticatedAPIConfig: APIConfig{APIKey: key},
		authenticatedEndpoints: []APIEndpointAndHandler{{
			EndpointAndHandler: EndpointAndHandler{
				Endpoint: "sendMessage",
				Handler:  func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) },
			},
			HTTPMethod: http.MethodPost,
		}},
	}
	m := h.setupAuthenticatedEndpoints()
	if m == nil {
		t.Fatal("setupAuthenticatedEndpoints() = nil, want a router")
	}

	tests := []struct {
		name   string
		method string
		path   string
		auth   string
		want   int
	}{
		{name: "matching method and key", method: http.MethodPost, path: "/simulated-hospital/api/sendMessage", auth: key, want: http.StatusOK},
		{name: "wrong key", method: http.MethodPost, path: "/simulated-hospital/api/sendMessage", auth: "wrong", want: http.StatusUnauthorized},
		{name: "wrong method", method: http.MethodGet, path: "/simulated-hospital/api/sendMessage", auth: key, want: http.StatusMethodNotAllowed},
		{name: "unknown path", method: http.MethodPost, path: "/simulated-hospital/api/other", auth: key, want: http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("Authorization", tc.auth)
			rec := httptest.NewRecorder()
			m.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Errorf("%s %s got status %d, want %d", tc.method, tc.path, rec.Code, tc.want)
			}
		})
	}
}
