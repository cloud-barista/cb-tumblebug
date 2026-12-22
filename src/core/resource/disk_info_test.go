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

package resource

import (
	"path/filepath"
	"testing"

	"github.com/cloud-barista/cb-tumblebug/src/core/common"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
)

func loadTestDiskInfo(t *testing.T) {
	t.Helper()
	prev := common.RuntimeDiskInfo
	t.Cleanup(func() {
		common.RuntimeDiskInfo = prev
	})
	if err := common.LoadDiskInfo(filepath.Join("..", "..", "..", "assets", "diskinfo.yaml")); err != nil {
		t.Fatalf("LoadDiskInfo failed: %v", err)
	}
}

func diskTypeNames(items []model.DiskTypeInfo) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.DiskType)
	}
	return out
}

func findDiskType(items []model.DiskTypeInfo, name string) (model.DiskTypeInfo, bool) {
	for _, it := range items {
		if it.DiskType == name {
			return it, true
		}
	}
	return model.DiskTypeInfo{}, false
}

func TestBuildDiskSupportInfo_TencentUnscopedAndLegacy(t *testing.T) {
	loadTestDiskInfo(t)

	unscoped := BuildDiskSupportInfo("tencent", DiskViewAvailable, DiskScopeFilter{})
	if !unscoped.Supported {
		t.Fatalf("expected tencent to be supported")
	}
	if unscoped.DefaultRootDiskType != "" {
		t.Errorf("unscoped DefaultRootDiskType = %q, want empty", unscoped.DefaultRootDiskType)
	}
	if unscoped.DefaultDataDiskType != "CLOUD_PREMIUM" {
		t.Errorf("unscoped DefaultDataDiskType = %q, want CLOUD_PREMIUM", unscoped.DefaultDataDiskType)
	}
	wantOrder := []string{"CLOUD_PREMIUM", "CLOUD_BSSD", "CLOUD_SSD", "CLOUD_HSSD", "CLOUD_TSSD"}
	gotOrder := diskTypeNames(unscoped.DiskTypes)
	if len(gotOrder) != len(wantOrder) {
		t.Fatalf("unscoped DiskTypes = %v, want %v", gotOrder, wantOrder)
	}
	for i := range wantOrder {
		if gotOrder[i] != wantOrder[i] {
			t.Errorf("unscoped DiskTypes[%d] = %q, want %q", i, gotOrder[i], wantOrder[i])
		}
	}

	for _, spec := range []string{"S5.MEDIUM4", "SA2.MEDIUM2"} {
		info := BuildDiskSupportInfo("tencent", DiskViewAvailable, DiskScopeFilter{CspSpecName: spec})
		if info.DefaultRootDiskType != "" {
			t.Errorf("%s: DefaultRootDiskType = %q, want empty", spec, info.DefaultRootDiskType)
		}
		if info.DefaultDataDiskType != "CLOUD_PREMIUM" {
			t.Errorf("%s: DefaultDataDiskType = %q, want CLOUD_PREMIUM", spec, info.DefaultDataDiskType)
		}
		for _, reqType := range []string{"CLOUD_PREMIUM", "CLOUD_BSSD", "CLOUD_SSD", "CLOUD_HSSD"} {
			if _, ok := findDiskType(info.DiskTypes, reqType); !ok {
				t.Errorf("%s: expected %s to be available, got %v", spec, reqType, diskTypeNames(info.DiskTypes))
			}
		}
	}
}

func TestBuildDiskSupportInfo_TencentAllSSDFamilies(t *testing.T) {
	loadTestDiskInfo(t)

	allSSDSpecs := []string{
		"SA5.MEDIUM4",
		"sa5.large8",
		"SA4.MEDIUM4",
		"S7.MEDIUM4",
		"S8.MEDIUM4",
		"C7.LARGE8",
		"M7.LARGE8",
		"M8.LARGE8",
		"MA4.LARGE8",
		"MA5.LARGE8",
		"MA9.LARGE8",
		"MA9e.LARGE8",
	}

	for _, spec := range allSSDSpecs {
		info := BuildDiskSupportInfo("tencent", DiskViewAvailable, DiskScopeFilter{CspSpecName: spec})
		if info.DefaultRootDiskType != "" {
			t.Errorf("%s: DefaultRootDiskType = %q, want empty", spec, info.DefaultRootDiskType)
		}
		if info.DefaultDataDiskType != "" {
			t.Errorf("%s: DefaultDataDiskType = %q, want empty (CLOUD_PREMIUM is out of scope)", spec, info.DefaultDataDiskType)
		}
		if _, ok := findDiskType(info.DiskTypes, "CLOUD_PREMIUM"); ok {
			t.Errorf("%s: CLOUD_PREMIUM should be excluded", spec)
		}
		if _, ok := findDiskType(info.DiskTypes, "CLOUD_SSD"); ok {
			t.Errorf("%s: CLOUD_SSD should be excluded", spec)
		}
		if len(info.DiskTypes) == 0 || info.DiskTypes[0].DiskType != "CLOUD_BSSD" {
			t.Errorf("%s: expected first available disk type CLOUD_BSSD, got %v", spec, diskTypeNames(info.DiskTypes))
		}
		if _, ok := findDiskType(info.DiskTypes, "CLOUD_HSSD"); !ok {
			t.Errorf("%s: expected CLOUD_HSSD to be available", spec)
		}
	}

	allView := BuildDiskSupportInfo("tencent", DiskViewAll, DiskScopeFilter{CspSpecName: "SA5.MEDIUM4"})
	if allView.DefaultRootDiskType != "" {
		t.Errorf("view=all SA5.MEDIUM4: DefaultRootDiskType = %q, want empty", allView.DefaultRootDiskType)
	}
	if allView.DefaultDataDiskType != "" {
		t.Errorf("view=all SA5.MEDIUM4: DefaultDataDiskType = %q, want empty", allView.DefaultDataDiskType)
	}
	for _, excluded := range []string{"CLOUD_PREMIUM", "CLOUD_SSD"} {
		dt, ok := findDiskType(allView.DiskTypes, excluded)
		if !ok {
			t.Fatalf("view=all SA5.MEDIUM4: expected %s entry", excluded)
		}
		if dt.Available {
			t.Errorf("view=all SA5.MEDIUM4: %s Available = true, want false", excluded)
		}
		if dt.UnavailableReason == "" {
			t.Errorf("view=all SA5.MEDIUM4: %s UnavailableReason is empty", excluded)
		}
	}
}

func TestBuildDiskSupportInfo_GCPDefaultDataDiskScoped(t *testing.T) {
	loadTestDiskInfo(t)

	n4 := BuildDiskSupportInfo("gcp", DiskViewAvailable, DiskScopeFilter{CspSpecName: "n4-standard-2"})
	if n4.DefaultDataDiskType != "" {
		t.Errorf("gcp n4-standard-2: DefaultDataDiskType = %q, want empty", n4.DefaultDataDiskType)
	}
	if _, ok := findDiskType(n4.DiskTypes, "pd-standard"); ok {
		t.Errorf("gcp n4-standard-2: pd-standard should be excluded")
	}

	e2 := BuildDiskSupportInfo("gcp", DiskViewAvailable, DiskScopeFilter{CspSpecName: "e2-medium"})
	if e2.DefaultDataDiskType != "pd-standard" {
		t.Errorf("gcp e2-medium: DefaultDataDiskType = %q, want pd-standard", e2.DefaultDataDiskType)
	}
}

func TestBuildDiskSupportInfo_NCPNativeTypes(t *testing.T) {
	loadTestDiskInfo(t)

	info := BuildDiskSupportInfo("ncp", DiskViewAvailable, DiskScopeFilter{})
	if !info.Supported {
		t.Fatalf("expected ncp to be supported")
	}
	if info.DefaultRootDiskType != "CB1" {
		t.Errorf("ncp DefaultRootDiskType = %q, want CB1", info.DefaultRootDiskType)
	}
	if info.DefaultDataDiskType != "FB1" {
		t.Errorf("ncp DefaultDataDiskType = %q, want FB1", info.DefaultDataDiskType)
	}

	wantOrder := []string{"CB1", "CB2", "FB1", "FB2"}
	gotOrder := diskTypeNames(info.DiskTypes)
	if len(gotOrder) != len(wantOrder) {
		t.Fatalf("ncp DiskTypes = %v, want %v", gotOrder, wantOrder)
	}
	for i := range wantOrder {
		if gotOrder[i] != wantOrder[i] {
			t.Errorf("ncp DiskTypes[%d] = %q, want %q", i, gotOrder[i], wantOrder[i])
		}
	}

	for _, dt := range []string{"CB1", "CB2"} {
		item, ok := findDiskType(info.DiskTypes, dt)
		if !ok {
			t.Fatalf("expected %s to exist", dt)
		}
		if !item.RootDisk || !item.DataDisk {
			t.Errorf("%s: RootDisk=%v DataDisk=%v, want true/true", dt, item.RootDisk, item.DataDisk)
		}
		if item.CBSpiderName != "" {
			t.Errorf("%s: CBSpiderName = %q, want empty", dt, item.CBSpiderName)
		}
	}

	for _, dt := range []string{"FB1", "FB2"} {
		item, ok := findDiskType(info.DiskTypes, dt)
		if !ok {
			t.Fatalf("expected %s to exist", dt)
		}
		if item.RootDisk || !item.DataDisk {
			t.Errorf("%s: RootDisk=%v DataDisk=%v, want false/true", dt, item.RootDisk, item.DataDisk)
		}
		if item.CBSpiderName != "" {
			t.Errorf("%s: CBSpiderName = %q, want empty", dt, item.CBSpiderName)
		}
	}

	for _, dt := range wantOrder {
		if got := ToCBSpiderDiskType("ncp", dt); got != dt {
			t.Errorf("ToCBSpiderDiskType(ncp, %q) = %q, want %q", dt, got, dt)
		}
		if got := FromCBSpiderDiskType("ncp", dt); got != dt {
			t.Errorf("FromCBSpiderDiskType(ncp, %q) = %q, want %q", dt, got, dt)
		}
	}

	for _, dt := range []string{"default", "SSD", "HDD"} {
		if got := ToCBSpiderDiskType("ncp", dt); got != dt {
			t.Errorf("ToCBSpiderDiskType(ncp, %q) = %q, want %q", dt, got, dt)
		}
	}
}
