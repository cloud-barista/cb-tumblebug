package infra

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/cloud-barista/cb-tumblebug/src/core/common"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
	"github.com/cloud-barista/cb-tumblebug/src/kvstore/kvstore"
)

func TestFetchNodeDetailsWithRetry_UsesSpiderVMEndpoint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("Method = %q, want %q", r.Method, http.MethodGet)
		}
		if r.URL.Path != "/vm/csp-vm-01" {
			t.Errorf("URL.Path = %q, want %q", r.URL.Path, "/vm/csp-vm-01")
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(model.SpiderVMInfo{
			KeyValueList: []model.KeyValue{{Key: "VpcId", Value: "vpc-123"}},
		})
	}))
	defer srv.Close()

	origURL := model.SpiderRestUrl
	model.SpiderRestUrl = srv.URL
	t.Cleanup(func() {
		model.SpiderRestUrl = origURL
	})

	kvList, err := fetchNodeDetailsWithRetry(model.NodeInfo{
		ConnectionName:  "aws-ap-northeast-2",
		CspResourceName: "csp-vm-01",
	})
	if err != nil {
		t.Fatalf("fetchNodeDetailsWithRetry() unexpected error: %v", err)
	}
	if len(kvList) != 1 {
		t.Fatalf("len(kvList) = %d, want 1", len(kvList))
	}
	if kvList[0].Key != "VpcId" {
		t.Errorf("kvList[0].Key = %q, want %q", kvList[0].Key, "VpcId")
	}
	if kvList[0].Value != "vpc-123" {
		t.Errorf("kvList[0].Value = %q, want %q", kvList[0].Value, "vpc-123")
	}
}

func TestGetAvailableDataDisks_HydratesNodeFromNodeGroup(t *testing.T) {
	const (
		nsID    = "ns-dd"
		infraID = "infra-dd"
		ngID    = "ng-1"
		nodeID  = "ng-1-1"
	)

	ngKey := common.GenInfraNodeGroupKey(nsID, infraID, ngID)
	ngVal, err := json.Marshal(model.NodeGroupInfo{
		Id:             ngID,
		ConnectionName: "aws-ap-northeast-2",
		Region:         model.RegionInfo{Region: "ap-northeast-2", Zone: "ap-northeast-2a"},
	})
	if err != nil {
		t.Fatalf("json.Marshal(NodeGroupInfo) unexpected error: %v", err)
	}
	if err := kvstore.Put(ngKey, string(ngVal)); err != nil {
		t.Fatalf("kvstore.Put(%q) unexpected error: %v", ngKey, err)
	}

	// Store an unhydrated Node record (empty ConnectionName) as Tumblebug persists it in kvstore.
	nodeKey := common.GenInfraKey(nsID, infraID, nodeID)
	nodeVal, err := json.Marshal(model.NodeInfo{
		Id:          nodeID,
		NodeGroupId: ngID,
	})
	if err != nil {
		t.Fatalf("json.Marshal(NodeInfo) unexpected error: %v", err)
	}
	if err := kvstore.Put(nodeKey, string(nodeVal)); err != nil {
		t.Fatalf("kvstore.Put(%q) unexpected error: %v", nodeKey, err)
	}

	disks := []model.DataDiskInfo{
		{
			Id:             "dd-avail",
			Name:           "dd-avail",
			ConnectionName: "aws-ap-northeast-2",
			Zone:           "ap-northeast-2a",
			Status:         model.DiskAvailable,
		},
		{
			Id:             "dd-other-zone",
			Name:           "dd-other-zone",
			ConnectionName: "aws-ap-northeast-2",
			Zone:           "ap-northeast-2c",
			Status:         model.DiskAvailable,
		},
		{
			Id:                   "dd-attached",
			Name:                 "dd-attached",
			ConnectionName:       "aws-ap-northeast-2",
			Zone:                 "ap-northeast-2a",
			Status:               model.DiskAttached,
			AssociatedObjectList: []string{"/ns/ns-dd/infra/infra-dd/node/ng-1-1"},
		},
	}

	var diskKeys []string
	for _, d := range disks {
		k := common.GenResourceKey(nsID, model.StrDataDisk, d.Id)
		diskKeys = append(diskKeys, k)
		v, err := json.Marshal(d)
		if err != nil {
			t.Fatalf("json.Marshal(DataDiskInfo) unexpected error: %v", err)
		}
		if err := kvstore.Put(k, string(v)); err != nil {
			t.Fatalf("kvstore.Put(%q) unexpected error: %v", k, err)
		}
	}

	t.Cleanup(func() {
		_ = kvstore.Delete(ngKey)
		_ = kvstore.Delete(nodeKey)
		for _, k := range diskKeys {
			_ = kvstore.Delete(k)
		}
	})

	res, err := GetAvailableDataDisks(nsID, infraID, nodeID, "")
	if err != nil {
		t.Fatalf("GetAvailableDataDisks(\"\") unexpected error: %v", err)
	}
	avail, ok := res.([]model.DataDiskInfo)
	if !ok {
		t.Fatalf("GetAvailableDataDisks(\"\") returned %T, want []model.DataDiskInfo", res)
	}
	if len(avail) != 1 {
		t.Fatalf("len(avail) = %d, want 1", len(avail))
	}
	if avail[0].Id != "dd-avail" {
		t.Errorf("avail[0].Id = %q, want %q", avail[0].Id, "dd-avail")
	}

	idRes, err := GetAvailableDataDisks(nsID, infraID, nodeID, "id")
	if err != nil {
		t.Fatalf("GetAvailableDataDisks(\"id\") unexpected error: %v", err)
	}
	idList, ok := idRes.([]string)
	if !ok {
		t.Fatalf("GetAvailableDataDisks(\"id\") returned %T, want []string", idRes)
	}
	if !slices.Equal(idList, []string{"dd-avail"}) {
		t.Errorf("idList = %v, want %v", idList, []string{"dd-avail"})
	}
}
