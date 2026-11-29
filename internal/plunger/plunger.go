/*
Copyright 2026.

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

// Package plunger decides which reconcilers the unified plunger binary runs.
//
// Cozystack's small "plunger" controllers historically each shipped as their
// own binary, image, chart and deployment. The unified cmd/plunger runs every
// reconciler the cluster can support and none it cannot: each reconciler is
// gated on the API it consumes being served, so a single deployment lands on
// any cluster shape (with or without Flux, with or without KubeOVN) without
// per-variant configuration.
package plunger

import (
	"fmt"
	"sort"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Controller names a reconciler the plunger binary knows how to run.
type Controller string

const (
	// Flux drains Cozystack's uninstall fences off Flux HelmReleases.
	Flux Controller = "flux"
	// KubeOVN watches the ovn-central deployment and reports NB/SB status.
	KubeOVN Controller = "kubeovn"
)

// known maps each controller to the group-version/resource whose presence
// marks the cluster as able to run it. A controller's reconciler would crash
// the manager at startup if its API were absent, so the gate must be a real
// served-resource check, not a configuration default.
var known = map[Controller]struct {
	groupVersion string
	resource     string
}{
	Flux:    {"helm.toolkit.fluxcd.io/v2", "helmreleases"},
	KubeOVN: {"kubeovn.io/v1", "vpcs"},
}

// All lists the known controllers in a stable order.
func All() []Controller {
	out := make([]Controller, 0, len(known))
	for c := range known {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// groupVersionDiscoverer is the slice of client-go discovery the gating
// needs. Declared locally so the package stays decoupled from the concrete
// client and testable with discovery/fake.
type groupVersionDiscoverer interface {
	ServerResourcesForGroupVersion(string) (*metav1.APIResourceList, error)
}

// Discover reports which controllers the cluster can run, by asking the API
// server which group-versions it serves. A missing group-version marks the
// controller unavailable rather than failing: partially installed platforms
// are the norm, not an error. Any other discovery error is returned, since a
// discovery the binary cannot read would also break the manager it feeds.
func Discover(d groupVersionDiscoverer) (map[Controller]bool, error) {
	available := make(map[Controller]bool, len(known))
	for c, want := range known {
		served, err := resourceServed(d, want.groupVersion, want.resource)
		if err != nil {
			return nil, fmt.Errorf("discover support for %q: %w", c, err)
		}
		available[c] = served
	}
	return available, nil
}

func resourceServed(d groupVersionDiscoverer, groupVersion, resource string) (bool, error) {
	list, err := d.ServerResourcesForGroupVersion(groupVersion)
	if apierrors.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, r := range list.APIResources {
		if r.Name == resource {
			return true, nil
		}
	}
	return false, nil
}

// Select resolves the --controllers flag. "auto" (the default) enables every
// available controller and fails when nothing is available, since a plunger
// that plunges nothing is a deployment error, not a no-op. An explicit list
// enables exactly the named controllers and fails when a named controller is
// unavailable or unknown: silently dropping a requested reconciler would hide
// a broken platform, and running one whose API is unserved would crash the
// manager.
func Select(requested string, available map[Controller]bool) ([]Controller, error) {
	requested = strings.TrimSpace(requested)
	if requested == "" || requested == "auto" {
		var out []Controller
		for _, c := range All() {
			if available[c] {
				out = append(out, c)
			}
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("auto mode found no supported APIs (%s); pass --controllers explicitly to override", knownAPIs())
		}
		return out, nil
	}

	var out []Controller
	for _, name := range strings.Split(requested, ",") {
		c := Controller(strings.TrimSpace(name))
		if _, ok := known[c]; !ok {
			return nil, fmt.Errorf("unknown controller %q (known: %s)", name, knownNames())
		}
		if !available[c] {
			return nil, fmt.Errorf("controller %q requested but %s %s is not served by this cluster", c, known[c].groupVersion, known[c].resource)
		}
		out = append(out, c)
	}
	return out, nil
}

// KnownNames lists the known controllers, for flag help text.
func KnownNames() string { return knownNames() }

func knownNames() string {
	names := make([]string, 0, len(known))
	for _, c := range All() {
		names = append(names, string(c))
	}
	return strings.Join(names, ", ")
}

func knownAPIs() string {
	apis := make([]string, 0, len(known))
	for _, c := range All() {
		apis = append(apis, known[c].groupVersion+"/"+known[c].resource)
	}
	return strings.Join(apis, ", ")
}
