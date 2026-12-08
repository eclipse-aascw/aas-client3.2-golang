// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package dynamic runs the dynamic part of the conformance check (see
// internal/conformance) in its tests: it calls every exported function of
// the API packages, which the generated functions_test.go lists, and checks
// the recorded requests against the OpenAPI.
//
// It is a package of its own, so that the static part still runs when an
// API package does not compile.
package dynamic
