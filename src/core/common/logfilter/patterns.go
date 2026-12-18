/*
Copyright 2019 The Cloud-Barista Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package logfilter provides centralized log filtering configuration with minimal dependencies.
// It defines shared skip patterns and related types for log filtering across the project.
//
// Usage:
//   - RequestSkipPatterns: Echo middleware request logging
//   - APISkipPatterns: API call logging/tracking
//   - InternalCallSkipPatterns: Internal HTTP client calls (Spider, Terrarium, etc.)
//
// Pattern Format:
//   - Method: HTTP method to match ("" = any method, "GET", "POST", etc.)
//   - Patterns: URL patterns that must ALL match (AND condition)
//   - Single pattern: {"/path"} - matches if URL contains "/path"
//   - Multiple patterns: {"/path", "param=value"} - matches if URL contains BOTH
//   - Exclude: URL patterns that cancel the rule if ANY matches
package logfilter

import "strings"

// SkipRule defines a log skip rule with optional method filtering
type SkipRule struct {
	Method   string   // HTTP method ("" = any, "GET", "POST", "PUT", "DELETE", etc.)
	Patterns []string // URL patterns - ALL must match (AND condition)
	Exclude  []string // URL patterns - ANY match cancels the rule
}

// Matches reports whether the rule applies to the given method and URL
func (r SkipRule) Matches(method, url string) bool {
	if r.Method != "" && r.Method != method {
		return false
	}
	for _, p := range r.Patterns {
		if !strings.Contains(url, p) {
			return false
		}
	}
	for _, e := range r.Exclude {
		if strings.Contains(url, e) {
			return false
		}
	}
	return true
}

// ShouldSkip reports whether any rule matches the given method and URL
func ShouldSkip(rules []SkipRule, method, url string) bool {
	for _, r := range rules {
		if r.Matches(method, url) {
			return true
		}
	}
	return false
}

// ==============================================================================
// REQUEST LOG SKIP PATTERNS
// Used by: Echo middleware (zerologger, request tracker)
// Purpose: Skip logging for high-frequency or utility endpoints
// ==============================================================================

var RequestSkipPatterns = []SkipRule{
	// Swagger/API documentation
	{Patterns: []string{"/tumblebug/api"}},

	// Health check and utility endpoints
	{Patterns: []string{"/tumblebug/readyz"}},
	{Patterns: []string{"/tumblebug/livez"}},
	{Patterns: []string{"/tumblebug/httpVersion"}},
	{Patterns: []string{"/tumblebug/testStreamResponse"}},

	// Request tracking endpoints (avoid recursive logging)
	{Patterns: []string{"/tumblebug/request"}},
	{Patterns: []string{"/tumblebug/requests"}},

	// SSE streaming & WebSocket interactive terminal endpoints — BodyDump and TracingMiddleware interfere with streaming/hijacked responses,
	// and one-time terminal tickets must not be retained in RequestMap history.
	{Method: "GET", Patterns: []string{"/stream/cmd/"}},
	{Patterns: []string{"/tumblebug/ws/terminal"}},
	{Method: "POST", Patterns: []string{"/terminal/ticket"}},

	// High-frequency polling endpoints from UI (cb-mapui)
	// These are called every 5-10 seconds and storing their large response bodies
	// in RequestMap causes unbounded memory growth (memory leak).
	// Infra list/status polling
	{Method: "GET", Patterns: []string{"/infra"}, Exclude: []string{"/control/"}},

	// Kubernetes cluster polling
	{Method: "GET", Patterns: []string{"/k8sCluster"}},

	// Merged kubeconfig: the response carries cluster credentials, which must not be kept in RequestMap history
	{Method: "POST", Patterns: []string{"/k8sCluster/kubeconfig"}},

	// Resource list polling (vNet, securityGroup, sshKey, etc.)
	{Method: "GET", Patterns: []string{"/resources/vNet"}},
	{Method: "GET", Patterns: []string{"/resources/securityGroup"}},
	{Method: "GET", Patterns: []string{"/resources/sshKey"}},
	{Method: "GET", Patterns: []string{"/resources/customImage"}},
	{Method: "GET", Patterns: []string{"/resources/dataDisk"}},
	{Method: "GET", Patterns: []string{"/resources/nlb"}},
	{Method: "GET", Patterns: []string{"/resources/objectStorage"}},
	{Method: "GET", Patterns: []string{"/objectStorage"}},
	{Method: "GET", Patterns: []string{"/resources/rdbms"}},
	{Method: "GET", Patterns: []string{"/rdbms"}},

	// Site-to-site VPN and Site polling
	{Method: "GET", Patterns: []string{"/vpn"}},
	{Method: "GET", Patterns: []string{"/site"}},

	// Periodic health checks and status polling
	{Method: "GET", Patterns: []string{"/healthz"}},
	{Method: "GET", Patterns: []string{"/task"}},
	{Method: "GET", Patterns: []string{"/infraAutopilot", "/status"}},
	{Method: "GET", Patterns: []string{"/registerCspResources/schedule"}},
	{Method: "GET", Patterns: []string{"/connConfig"}},

	// Platform service lookups the UI makes on its own; with showSecrets=true the answer
	// carries tokens, which must not be kept in the request history
	{Method: "GET", Patterns: []string{"/tumblebug/observability"}},
	{Method: "GET", Patterns: []string{"/tumblebug/notifier"}},
}

// ==============================================================================
// API LOG SKIP PATTERNS
// Used by: API call logging middleware
// Purpose: Skip verbose logging for frequently polled or list endpoints
// ==============================================================================

var APISkipPatterns = []SkipRule{
	// Swagger/API documentation
	{Patterns: []string{"/tumblebug/api"}},

	// Health check endpoints
	{Patterns: []string{"/tumblebug/readyz"}},
	{Patterns: []string{"/tumblebug/livez"}},
	{Patterns: []string{"/tumblebug/httpVersion"}},
	{Patterns: []string{"/tumblebug/ws/terminal"}},

	// Infra polling (very frequent) - GET only; keep control actions (terminate, suspend, ...) logged
	{Method: "GET", Patterns: []string{"/infra"}, Exclude: []string{"/control/"}},

	// Kubernetes cluster operations - GET only
	{Method: "GET", Patterns: []string{"/k8sCluster"}},

	// Resource list operations (frequent polling from UI) - GET only
	{Method: "GET", Patterns: []string{"/resources/vNet"}},
	{Method: "GET", Patterns: []string{"/resources/securityGroup"}},
	{Method: "GET", Patterns: []string{"/resources/sshKey"}},
	{Method: "GET", Patterns: []string{"/resources/customImage"}},
	{Method: "GET", Patterns: []string{"/resources/dataDisk"}},
	{Method: "GET", Patterns: []string{"/resources/nlb"}},
	{Method: "GET", Patterns: []string{"/resources/objectStorage"}},
	{Method: "GET", Patterns: []string{"/objectStorage"}},
	{Method: "GET", Patterns: []string{"/resources/rdbms"}},
	{Method: "GET", Patterns: []string{"/rdbms"}},

	// Site-to-site VPN and Site polling
	{Method: "GET", Patterns: []string{"/vpn"}},
	{Method: "GET", Patterns: []string{"/site"}},

	// Periodic health checks and status polling
	{Method: "GET", Patterns: []string{"/healthz"}},
	{Method: "GET", Patterns: []string{"/task"}},
	{Method: "GET", Patterns: []string{"/infraAutopilot", "/status"}},
	{Method: "GET", Patterns: []string{"/registerCspResources/schedule"}},
	{Method: "GET", Patterns: []string{"/connConfig"}},
}

// ==============================================================================
// INTERNAL CALL LOG SKIP PATTERNS
// Used by: Internal HTTP client (client.go)
// Purpose: Skip logging for high-frequency internal API calls
// ==============================================================================

var InternalCallSkipPatterns = []SkipRule{
	// Spider registration APIs (high frequency during init/sync) - any method
	{Patterns: []string{"/spider/region"}},
	{Patterns: []string{"/spider/credential"}},
	{Patterns: []string{"/spider/driver"}},
	{Patterns: []string{"/spider/connectionconfig"}},

	{Patterns: []string{"/spider/keypair"}},

	// Examples with method filtering:
	// {Method: "GET", Patterns: []string{"/spider/vm", "option=status"}},  // GET VM status only
	// {Method: "POST", Patterns: []string{"/spider/vm"}},                   // POST VM creation
	// {Patterns: []string{"/terrarium/"}},                                  // Any method for terrarium
}
