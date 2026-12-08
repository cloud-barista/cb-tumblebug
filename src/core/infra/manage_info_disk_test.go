package infra

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloud-barista/cb-tumblebug/src/core/common"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
	"github.com/cloud-barista/cb-tumblebug/src/kvstore/kvstore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFetchNodeDetailsWithRetry_UsesSpiderVMEndpoint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/vm/csp-vm-01", r.URL.Path)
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
	require.NoError(t, err)
	require.Len(t, kvList, 1)
	assert.Equal(t, "VpcId", kvList[0].Key)
	assert.Equal(t, "vpc-123", kvList[0].Value)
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
	require.NoError(t, err)
	require.NoError(t, kvstore.Put(ngKey, string(ngVal)))

	// Store an unhydrated Node record (empty ConnectionName) as Tumblebug persists it in kvstore.
	nodeKey := common.GenInfraKey(nsID, infraID, nodeID)
	nodeVal, err := json.Marshal(model.NodeInfo{
		Id:          nodeID,
		NodeGroupId: ngID,
	})
	require.NoError(t, err)
	require.NoError(t, kvstore.Put(nodeKey, string(nodeVal)))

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
		require.NoError(t, err)
		require.NoError(t, kvstore.Put(k, string(v)))
	}

	t.Cleanup(func() {
		_ = kvstore.Delete(ngKey)
		_ = kvstore.Delete(nodeKey)
		for _, k := range diskKeys {
			_ = kvstore.Delete(k)
		}
	})

	res, err := GetAvailableDataDisks(nsID, infraID, nodeID, "")
	require.NoError(t, err)
	avail, ok := res.([]model.DataDiskInfo)
	require.True(t, ok)
	require.Len(t, avail, 1)
	assert.Equal(t, "dd-avail", avail[0].Id)

	idRes, err := GetAvailableDataDisks(nsID, infraID, nodeID, "id")
	require.NoError(t, err)
	idList, ok := idRes.([]string)
	require.True(t, ok)
	assert.Equal(t, []string{"dd-avail"}, idList)
}
