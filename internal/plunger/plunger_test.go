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

package plunger

import (
	"errors"
	"strings"
	"testing"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// stubDiscoverer answers ServerResourcesForGroupVersion from a table, the way
// the API server would: an absent group-version is a NotFound, everything else
// is caller error surfaced through the same interface.
type stubDiscoverer struct {
	lists map[string]*metav1.APIResourceList
	err   error
}

func (s stubDiscoverer) ServerResourcesForGroupVersion(gv string) (*metav1.APIResourceList, error) {
	if s.err != nil {
		return nil, s.err
	}
	list, ok := s.lists[gv]
	if !ok {
		return nil, apierrors.NewNotFound(schema.GroupResource{Resource: gv}, gv)
	}
	return list, nil
}

func resourceList(groupVersion string, resources ...string) *metav1.APIResourceList {
	list := &metav1.APIResourceList{GroupVersion: groupVersion}
	for _, name := range resources {
		list.APIResources = append(list.APIResources, metav1.APIResource{Name: name})
	}
	return list
}

func TestDiscoverEnablesOnlyServedAPIs(t *testing.T) {
	available, err := Discover(stubDiscoverer{lists: map[string]*metav1.APIResourceList{
		"helm.toolkit.fluxcd.io/v2": resourceList("helm.toolkit.fluxcd.io/v2", "helmreleases"),
		// kubeovn.io/v1 missing entirely.
	}})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if !available[Flux] {
		t.Error("expected Flux available: helmreleases is served")
	}
	if available[KubeOVN] {
		t.Error("expected KubeOVN unavailable: kubeovn.io/v1 is not served")
	}
}

func TestDiscoverGroupVersionPresentButResourceAbsent(t *testing.T) {
	available, err := Discover(stubDiscoverer{lists: map[string]*metav1.APIResourceList{
		"helm.toolkit.fluxcd.io/v2": resourceList("helm.toolkit.fluxcd.io/v2", "helmrepositories"),
		"kubeovn.io/v1":             resourceList("kubeovn.io/v1", "vpcs"),
	}})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if available[Flux] {
		t.Error("expected Flux unavailable: group served but helmreleases is not in it")
	}
	if !available[KubeOVN] {
		t.Error("expected KubeOVN available: vpcs is served")
	}
}

func TestDiscoverEmptyCluster(t *testing.T) {
	available, err := Discover(stubDiscoverer{lists: map[string]*metav1.APIResourceList{}})
	if err != nil {
		t.Fatalf("Discover on an empty cluster must not fail: %v", err)
	}
	for _, c := range All() {
		if available[c] {
			t.Errorf("expected %q unavailable on an empty cluster", c)
		}
	}
}

func TestDiscoverPropagatesRealErrors(t *testing.T) {
	boom := errors.New("connection refused")
	_, err := Discover(stubDiscoverer{err: boom})
	if !errors.Is(err, boom) {
		t.Fatalf("expected the discovery error wrapped, got %v", err)
	}
}

func TestSelectAutoPicksEveryAvailableController(t *testing.T) {
	got, err := Select("auto", map[Controller]bool{Flux: true, KubeOVN: false})
	if err != nil {
		t.Fatalf("Select: %v", err)
	}
	if len(got) != 1 || got[0] != Flux {
		t.Fatalf("expected [flux], got %v", got)
	}
}

func TestSelectAutoEmptyMeansMisconfiguration(t *testing.T) {
	if _, err := Select("", map[Controller]bool{Flux: false, KubeOVN: false}); err == nil {
		t.Fatal("expected an error when auto mode finds nothing to run")
	}
}

func TestSelectExplicitList(t *testing.T) {
	got, err := Select(" flux, kubeovn ", map[Controller]bool{Flux: true, KubeOVN: true})
	if err != nil {
		t.Fatalf("Select: %v", err)
	}
	if len(got) != 2 || got[0] != Flux || got[1] != KubeOVN {
		t.Fatalf("expected [flux kubeovn] in stable order, got %v", got)
	}
}

func TestSelectExplicitUnavailableIsAnError(t *testing.T) {
	_, err := Select("kubeovn", map[Controller]bool{Flux: true, KubeOVN: false})
	if err == nil {
		t.Fatal("expected an error when a requested controller's API is not served")
	}
	if !strings.Contains(err.Error(), "kubeovn") {
		t.Fatalf("error should name the controller, got %v", err)
	}
}

func TestSelectUnknownNameIsAnError(t *testing.T) {
	_, err := Select("bogus", map[Controller]bool{Flux: true, KubeOVN: true})
	if err == nil {
		t.Fatal("expected an error for an unknown controller")
	}
	if !strings.Contains(err.Error(), "bogus") || !strings.Contains(err.Error(), "flux") {
		t.Fatalf("error should name the bad value and the known controllers, got %v", err)
	}
}
