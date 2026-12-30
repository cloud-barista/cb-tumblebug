/*
Copyright 2019 The Cloud-Barista Authors.
<!-- SPDX-License-Identifier: Apache-2.0 -->
*/

package resource

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/cloud-barista/cb-tumblebug/src/core/common"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
	"github.com/cloud-barista/cb-tumblebug/src/kvstore/kvstore"
	"github.com/cloud-barista/cb-tumblebug/src/kvstore/kvtest"
)

func setupMemoryKv(t *testing.T) {
	t.Helper()
	cleanup := kvstore.SetTestStore(kvtest.NewMemoryStore())
	t.Cleanup(cleanup)
}

func TestVNetDeletionRequestedAtSurvivesMarshal(t *testing.T) {
	const ts = "2026-12-22T02:00:00Z"
	v := model.VNetInfo{
		Id:                  "vnet-1",
		Status:              model.NetworkStatusDeleting,
		DeletionRequestedAt: ts,
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	var got model.VNetInfo
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if got.DeletionRequestedAt != ts {
		t.Errorf("DeletionRequestedAt = %q, want %q", got.DeletionRequestedAt, ts)
	}
}

func TestMarkVNetDeleteFailedPreservesAssociations(t *testing.T) {
	setupMemoryKv(t)
	nsId, vNetId := "ns-assoc", "vnet-assoc"
	vNetKey := common.GenResourceKey(nsId, model.StrVNet, vNetId)

	initial := model.VNetInfo{
		ResourceType:         model.StrVNet,
		Id:                   vNetId,
		Name:                 vNetId,
		Status:               model.NetworkStatusDeleting,
		AssociatedObjectList: []string{"/ns/ns-assoc/infra/i1/node/n1"},
	}
	raw, _ := json.Marshal(initial)
	if err := kvstore.Put(vNetKey, string(raw)); err != nil {
		t.Fatalf("kvstore.Put failed: %v", err)
	}

	// Simulate stale snapshot with empty AssociatedObjectList passed to markVNetDeleteFailed.
	stale := initial
	stale.AssociatedObjectList = nil
	markVNetDeleteFailed(nsId, vNetId, vNetKey, &stale, errors.New("boom"))

	kv, exists, err := kvstore.GetKv(vNetKey)
	if err != nil || !exists {
		t.Fatalf("expected vNet record to exist: exists=%v err=%v", exists, err)
	}
	var got model.VNetInfo
	if err := json.Unmarshal([]byte(kv.Value), &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got.Status != model.NetworkStatusFailed {
		t.Errorf("Status = %q, want %q", got.Status, model.NetworkStatusFailed)
	}
	if got.DeletionRequestedAt == "" {
		t.Error("expected DeletionRequestedAt to be populated")
	}
	if !slices.Equal(got.AssociatedObjectList, initial.AssociatedObjectList) {
		t.Errorf("AssociatedObjectList = %v, want %v", got.AssociatedObjectList, initial.AssociatedObjectList)
	}
}

func TestCleanupLocalResourceRecordDeletesSubnetLabels(t *testing.T) {
	setupMemoryKv(t)
	nsId, vNetId := "ns-lbl", "vnet-lbl"
	vNetKey := common.GenResourceKey(nsId, model.StrVNet, vNetId)
	subKey := common.GenChildResourceKey(nsId, model.StrSubnet, vNetId, "sub-1")
	_ = kvstore.Put(vNetKey, `{}`)
	_ = kvstore.Put(subKey, `{}`)
	_ = kvstore.Put("/label/"+model.StrVNet+"/vnet-uid", `{}`)
	_ = kvstore.Put("/label/"+model.StrSubnet+"/sub-uid", `{}`)
	_ = kvstore.Put("/label/"+model.StrSubnet+"/legacy-sub-name", `{}`)

	subnets := []model.SubnetInfo{{Id: "sub-1", Uid: "sub-uid", CspResourceName: "legacy-sub-name"}}
	if err := cleanupLocalResourceRecord(nsId, model.StrVNet, vNetId, vNetKey, "vnet-uid", subnets); err != nil {
		t.Fatalf("cleanupLocalResourceRecord failed: %v", err)
	}

	for _, k := range []string{
		vNetKey,
		subKey,
		"/label/" + model.StrVNet + "/vnet-uid",
		"/label/" + model.StrSubnet + "/sub-uid",
		"/label/" + model.StrSubnet + "/legacy-sub-name",
	} {
		if _, exists, _ := kvstore.GetKv(k); exists {
			t.Errorf("expected key %q to be deleted", k)
		}
	}
}

func TestDeleteVNetInFlightReturnsErrDeletionInProgress(t *testing.T) {
	setupMemoryKv(t)
	nsId, vNetId := "ns-flight", "vnet-flight"
	slot := deletionSlotKey(nsId, model.StrVNet, vNetId)
	deletionInFlight.Store(slot, struct{}{})
	defer deletionInFlight.Delete(slot)

	_, err := DeleteVNet(nsId, vNetId, ActionWithSubnets.String())
	if !errors.Is(err, ErrDeletionInProgress) {
		t.Fatalf("DeleteVNet err = %v, want ErrDeletionInProgress", err)
	}
}

func TestDeleteVNet404RepairsAndRetries(t *testing.T) {
	setupMemoryKv(t)
	origURL := model.SpiderRestUrl
	defer func() { model.SpiderRestUrl = origURL }()

	var deleteCalls atomic.Int32
	var regCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/vpc/"):
			n := deleteCalls.Add(1)
			if n == 1 {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"message":"does not exist in connection"}`))
				return
			}
			_, _ = w.Write([]byte(`{"Result":"true"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/regvpc":
			regCalls.Add(1)
			_, _ = w.Write([]byte(`{"IId":{"NameId":"sp-vnet-1","SystemId":"vpc-123"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/allvpc":
			if deleteCalls.Load() < 2 {
				_, _ = w.Write([]byte(`{"AllList":{"MappedList":[],"OnlyCSPList":[{"NameId":"sp-vnet-1","SystemId":"vpc-123"}],"OnlySpiderList":[]}}`))
				return
			}
			_, _ = w.Write([]byte(`{"AllList":{"MappedList":[],"OnlyCSPList":[],"OnlySpiderList":[]}}`))
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/vpc/"):
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	model.SpiderRestUrl = srv.URL

	origAttempts, origInterval := deleteGatePollAttempts, deleteGatePollInterval
	_ = origAttempts
	_ = origInterval

	nsId, vNetId := "ns-rep", "vnet-rep"
	vNetKey := common.GenResourceKey(nsId, model.StrVNet, vNetId)
	v := model.VNetInfo{
		ResourceType:    model.StrVNet,
		Id:              vNetId,
		Name:            vNetId,
		Uid:             "uid-rep",
		CspResourceId:   "vpc-123",
		CspResourceName: "sp-vnet-1",
		ConnectionName:  "aws-test",
		Status:          model.NetworkStatusAvailable,
	}
	raw, _ := json.Marshal(v)
	_ = kvstore.Put(vNetKey, string(raw))

	if _, err := DeleteVNet(nsId, vNetId, ActionWithSubnets.String()); err != nil {
		t.Fatalf("DeleteVNet failed: %v", err)
	}
	if regCalls.Load() != 1 {
		t.Errorf("regvpc calls = %d, want 1", regCalls.Load())
	}
	if deleteCalls.Load() != 2 {
		t.Errorf("DELETE calls = %d, want 2", deleteCalls.Load())
	}
	if _, exists, _ := kvstore.GetKv(vNetKey); exists {
		t.Error("expected vNet key to be deleted after repair and retry")
	}
}

func TestUpdateAssociatedObjectListAndPutResourceObjectConcurrent(t *testing.T) {
	setupMemoryKv(t)
	nsId, vNetId := "ns-race", "vnet-race"
	key := common.GenResourceKey(nsId, model.StrVNet, vNetId)
	initObj := model.VNetInfo{
		ResourceType:         model.StrVNet,
		Id:                   vNetId,
		Name:                 vNetId,
		Status:               model.NetworkStatusAvailable,
		AssociatedObjectList: []string{},
	}
	b, _ := json.Marshal(initObj)
	if err := kvstore.Put(key, string(b)); err != nil {
		t.Fatalf("kvstore.Put failed: %v", err)
	}

	const n = 20
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(2)
		go func(idx int) {
			defer wg.Done()
			objKey := fmt.Sprintf("/ns/%s/infra/i1/node/n-%d", nsId, idx)
			if _, err := UpdateAssociatedObjectList(nsId, model.StrVNet, vNetId, model.StrAdd, objKey); err != nil {
				t.Errorf("UpdateAssociatedObjectList add failed: %v", err)
			}
		}(i)
		go func(idx int) {
			defer wg.Done()
			snap := initObj
			snap.Description = fmt.Sprintf("update-%d", idx)
			val, _ := json.Marshal(snap)
			if err := PutResourceObject(key, val); err != nil {
				t.Errorf("PutResourceObject failed: %v", err)
			}
		}(i)
	}
	wg.Wait()

	kv, exists, err := kvstore.GetKv(key)
	if err != nil || !exists {
		t.Fatalf("expected key to exist: exists=%v err=%v", exists, err)
	}
	var got model.VNetInfo
	if err := json.Unmarshal([]byte(kv.Value), &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if len(got.AssociatedObjectList) != n {
		t.Errorf("len(AssociatedObjectList) = %d, want %d (lost update under concurrency)", len(got.AssociatedObjectList), n)
	}
}

func TestCreateVNetExplicitErrorDeletesStubAndAmbiguousRetainsFailed(t *testing.T) {
	setupMemoryKv(t)
	origURL := model.SpiderRestUrl
	defer func() { model.SpiderRestUrl = origURL }()

	nsId := "ns-create"
	// Case 1: explicit HTTP 500 -> local stub deleted
	srv500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"message":"cidr invalid"}`))
	}))
	model.SpiderRestUrl = srv500.URL
	req1 := &model.VNetReq{
		Name:           "vnet-http-err",
		ConnectionName: "aws-test",
		CidrBlock:      "10.0.0.0/16",
		SubnetInfoList: []model.SubnetReq{{Name: "sub-1", IPv4_CIDR: "10.0.1.0/24"}},
	}
	_, err := CreateVNet(context.Background(), nsId, req1)
	srv500.Close()
	if err == nil {
		t.Fatal("expected error on HTTP 500")
	}
	if _, exists, _ := kvstore.GetKv(common.GenResourceKey(nsId, model.StrVNet, req1.Name)); exists {
		t.Error("expected local stub to be deleted on explicit HTTP error")
	}

	// Case 2: ambiguous connection error (no HTTP status) -> Failed(CreationFailed) retained
	model.SpiderRestUrl = "http://127.0.0.1:1"
	req2 := &model.VNetReq{
		Name:           "vnet-ambig-err",
		ConnectionName: "aws-test",
		CidrBlock:      "10.1.0.0/16",
		SubnetInfoList: []model.SubnetReq{{Name: "sub-1", IPv4_CIDR: "10.1.1.0/24"}},
	}
	_, err = CreateVNet(context.Background(), nsId, req2)
	if err == nil {
		t.Fatal("expected error on unreachable Spider")
	}
	kv, exists, _ := kvstore.GetKv(common.GenResourceKey(nsId, model.StrVNet, req2.Name))
	if !exists {
		t.Fatal("expected Failed record to be retained on ambiguous transport error")
	}
	var got model.VNetInfo
	if err := json.Unmarshal([]byte(kv.Value), &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got.Status != model.NetworkStatusFailed {
		t.Errorf("Status = %q, want %q", got.Status, model.NetworkStatusFailed)
	}
	if got.Uid == "" {
		t.Error("expected Uid to be retained on Failed record")
	}
	if got.CspResourceName != got.Uid {
		t.Errorf("CspResourceName = %q, want %q", got.CspResourceName, got.Uid)
	}
	if len(got.SubnetInfoList) != 1 || got.SubnetInfoList[0].CspResourceName != got.SubnetInfoList[0].Uid {
		t.Errorf("expected subnet CspResourceName to match Uid, got %+v", got.SubnetInfoList)
	}
	if got.SubnetInfoList[0].ConnectionName != req2.ConnectionName {
		t.Errorf("subnet ConnectionName = %q, want %q", got.SubnetInfoList[0].ConnectionName, req2.ConnectionName)
	}
}

func TestDeleteVNetNonexistentReturnsNotFoundMsg(t *testing.T) {
	setupMemoryKv(t)
	_, err := DeleteVNet("ns-missing", "vnet-missing", ActionWithSubnets.String())
	if err == nil || !strings.Contains(err.Error(), "does not exist, vNet: vnet-missing") {
		t.Fatalf("DeleteVNet err = %v, want message containing 'does not exist, vNet: vnet-missing'", err)
	}
}

func TestDeleteVNet404RepairOnSecondAttempt(t *testing.T) {
	setupMemoryKv(t)
	origURL := model.SpiderRestUrl
	defer func() { model.SpiderRestUrl = origURL }()

	var deleteCalls atomic.Int32
	var regCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/vpc/"):
			switch deleteCalls.Add(1) {
			case 1:
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"message":"transient 503"}`))
			case 2:
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"message":"does not exist in connection"}`))
			default:
				_, _ = w.Write([]byte(`{"Result":"true"}`))
			}
		case r.Method == http.MethodPost && r.URL.Path == "/regvpc":
			regCalls.Add(1)
			_, _ = w.Write([]byte(`{"IId":{"NameId":"sp-vnet-2","SystemId":"vpc-456"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/allvpc":
			if deleteCalls.Load() < 3 {
				_, _ = w.Write([]byte(`{"AllList":{"MappedList":[],"OnlyCSPList":[{"NameId":"sp-vnet-2","SystemId":"vpc-456"}],"OnlySpiderList":[]}}`))
				return
			}
			_, _ = w.Write([]byte(`{"AllList":{"MappedList":[],"OnlyCSPList":[],"OnlySpiderList":[]}}`))
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/vpc/"):
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	model.SpiderRestUrl = srv.URL

	nsId, vNetId := "ns-rep2", "vnet-rep2"
	vNetKey := common.GenResourceKey(nsId, model.StrVNet, vNetId)
	v := model.VNetInfo{
		ResourceType:    model.StrVNet,
		Id:              vNetId,
		Name:            vNetId,
		Uid:             "uid-rep2",
		CspResourceId:   "vpc-456",
		CspResourceName: "sp-vnet-2",
		ConnectionName:  "aws-test",
		Status:          model.NetworkStatusAvailable,
	}
	raw, _ := json.Marshal(v)
	_ = kvstore.Put(vNetKey, string(raw))

	if _, err := DeleteVNet(nsId, vNetId, ActionWithSubnets.String()); err != nil {
		t.Fatalf("DeleteVNet failed: %v", err)
	}
	if regCalls.Load() != 1 {
		t.Errorf("regvpc calls = %d, want 1", regCalls.Load())
	}
	if deleteCalls.Load() != 3 {
		t.Errorf("DELETE calls = %d, want 3", deleteCalls.Load())
	}
	if _, exists, _ := kvstore.GetKv(vNetKey); exists {
		t.Error("expected vNet key to be deleted after repair retry on second attempt")
	}
}

func TestDeleteSubnetInUseDoesNotCorruptStatus(t *testing.T) {
	setupMemoryKv(t)
	nsId, vNetId, subId := "ns-inuse", "vnet-1", "sub-1"
	vNetKey := common.GenResourceKey(nsId, model.StrVNet, vNetId)
	subKey := common.GenChildResourceKey(nsId, model.StrSubnet, vNetId, subId)
	nodeKey := common.GenChildResourceKey(nsId, model.StrNode, "infra-1", "node-1")

	vNet := model.VNetInfo{ResourceType: model.StrVNet, Id: vNetId, Name: vNetId, Status: model.NetworkStatusAvailable}
	sub := model.SubnetInfo{ResourceType: model.StrSubnet, Id: subId, Name: subId, Status: model.NetworkStatusAvailable}
	node := model.NodeInfo{Id: "node-1", VNetId: vNetId, SubnetId: subId}
	nodeLabel := model.LabelInfo{
		ResourceKey: nodeKey,
		Labels: map[string]string{
			model.LabelSubnetId: subId,
			model.LabelVNetId:   vNetId,
		},
	}

	vb, _ := json.Marshal(vNet)
	sb, _ := json.Marshal(sub)
	nb, _ := json.Marshal(node)
	lb, _ := json.Marshal(nodeLabel)
	_ = kvstore.Put(vNetKey, string(vb))
	_ = kvstore.Put(subKey, string(sb))
	_ = kvstore.Put(nodeKey, string(nb))
	_ = kvstore.Put("/label/"+model.StrNode+"/node-uid-1", string(lb))

	if _, err := DeleteSubnet(nsId, vNetId, subId, ActionNone.String()); err == nil {
		t.Fatal("expected DeleteSubnet to fail while referenced by a node")
	}
	kv, exists, _ := kvstore.GetKv(subKey)
	if !exists {
		t.Fatal("expected subnet record to remain")
	}
	var got model.SubnetInfo
	if err := json.Unmarshal([]byte(kv.Value), &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got.Status != model.NetworkStatusAvailable {
		t.Errorf("Status = %q, want %q (inUse must not mark subnet Failed)", got.Status, model.NetworkStatusAvailable)
	}
}

type errGetStore struct {
	kvstore.Store
	failKey string
	err     error
}

func (s *errGetStore) Get(key string) (string, bool, error) {
	if key == s.failKey {
		return "", false, s.err
	}
	return s.Store.Get(key)
}

func TestGetLiveAssociatedObjectListFailsClosedOnKvError(t *testing.T) {
	base := kvtest.NewMemoryStore()
	nsId, vNetId := "ns-assoc-err", "vnet-assoc-err"
	vNetKey := common.GenResourceKey(nsId, model.StrVNet, vNetId)
	liveKey := "/ns/" + nsId + "/infra/i1/node/live"
	deadKey := "/ns/" + nsId + "/infra/i1/node/dead"

	_ = base.Put(liveKey, `{"id":"live"}`)
	vNet := model.VNetInfo{
		ResourceType:         model.StrVNet,
		Id:                   vNetId,
		Name:                 vNetId,
		Status:               model.NetworkStatusAvailable,
		AssociatedObjectList: []string{liveKey, deadKey},
	}
	raw, _ := json.Marshal(vNet)
	_ = base.Put(vNetKey, string(raw))

	wrapped := &errGetStore{
		Store:   base,
		failKey: liveKey,
		err:     errors.New("etcd transient timeout"),
	}
	cleanup := kvstore.SetTestStore(wrapped)
	t.Cleanup(cleanup)

	live, err := GetLiveAssociatedObjectList(nsId, model.StrVNet, vNetId, true)
	if err == nil {
		t.Fatal("expected error from GetLiveAssociatedObjectList when kvstore.Get fails")
	}
	if live != nil {
		t.Errorf("expected nil live slice on error, got %v", live)
	}

	kv, exists, getErr := base.GetKv(vNetKey)
	if getErr != nil || !exists {
		t.Fatalf("expected vNet record to remain: exists=%v err=%v", exists, getErr)
	}
	var got model.VNetInfo
	if err := json.Unmarshal([]byte(kv.Value), &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if !slices.Equal(got.AssociatedObjectList, vNet.AssociatedObjectList) {
		t.Errorf("AssociatedObjectList = %v, want %v (must not prune on kvstore error)", got.AssociatedObjectList, vNet.AssociatedObjectList)
	}
}

func TestDeleteSubnetFailureReturnsErrDeletionUnconfirmed(t *testing.T) {
	setupMemoryKv(t)
	origURL := model.SpiderRestUrl
	defer func() { model.SpiderRestUrl = origURL }()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Result":"false"}`))
	}))
	defer srv.Close()
	model.SpiderRestUrl = srv.URL

	nsId, vNetId, subId := "ns-sub-fail", "vnet-1", "sub-1"
	vNetKey := common.GenResourceKey(nsId, model.StrVNet, vNetId)
	subKey := common.GenChildResourceKey(nsId, model.StrSubnet, vNetId, subId)

	vNet := model.VNetInfo{
		ResourceType:    model.StrVNet,
		Id:              vNetId,
		Name:            vNetId,
		CspResourceName: "sp-vnet-1",
		ConnectionName:  "aws-test",
		Status:          model.NetworkStatusAvailable,
	}
	sub := model.SubnetInfo{
		ResourceType:    model.StrSubnet,
		Id:              subId,
		Name:            subId,
		CspVNetName:     "sp-vnet-1",
		CspResourceName: "sp-sub-1",
		ConnectionName:  "aws-test",
		Status:          model.NetworkStatusAvailable,
	}
	vb, _ := json.Marshal(vNet)
	sb, _ := json.Marshal(sub)
	_ = kvstore.Put(vNetKey, string(vb))
	_ = kvstore.Put(subKey, string(sb))

	_, err := DeleteSubnet(nsId, vNetId, subId, ActionNone.String())
	if !errors.Is(err, ErrDeletionUnconfirmed) {
		t.Fatalf("DeleteSubnet (non-force) err = %v, want ErrDeletionUnconfirmed", err)
	}
	kv, exists, _ := kvstore.GetKv(subKey)
	if !exists {
		t.Fatal("expected subnet record to remain after unconfirmed deletion")
	}
	var got model.SubnetInfo
	if err := json.Unmarshal([]byte(kv.Value), &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got.Status != model.NetworkStatusFailed {
		t.Errorf("Status = %q, want %q", got.Status, model.NetworkStatusFailed)
	}

	_, forceErr := DeleteSubnet(nsId, vNetId, subId, ActionForce.String())
	if forceErr == nil {
		t.Fatal("expected DeleteSubnet (force) to return error on Result=false")
	}
	if errors.Is(forceErr, ErrDeletionUnconfirmed) {
		t.Errorf("DeleteSubnet (force) err = %v, must not wrap ErrDeletionUnconfirmed", forceErr)
	}
}

func TestRegisterVNetBlockedByTombstoneReturnsErrTombstoneNameConflict(t *testing.T) {
	setupMemoryKv(t)
	nsId, vNetId := "ns-reg-ts", "vnet-ts"
	connCfg := model.ConnConfig{
		ConfigName:   "aws-test",
		ProviderName: "aws",
	}
	cb, _ := json.Marshal(connCfg)
	_ = kvstore.Put(common.GenConnectionKey("aws-test"), string(cb))

	vNet := model.VNetInfo{
		ResourceType:        model.StrVNet,
		Id:                  vNetId,
		Name:                vNetId,
		ConnectionName:      "aws-test",
		Status:              model.NetworkStatusFailed,
		DeletionRequestedAt: "2026-12-22T02:00:00Z",
	}
	vb, _ := json.Marshal(vNet)
	_ = kvstore.Put(common.GenResourceKey(nsId, model.StrVNet, vNetId), string(vb))

	_, err := RegisterVNet(context.Background(), nsId, &model.RegisterVNetReq{
		Name:           vNetId,
		ConnectionName: "aws-test",
		CspResourceId:  "vpc-123",
	})
	if !errors.Is(err, ErrTombstoneNameConflict) {
		t.Fatalf("RegisterVNet err = %v, want ErrTombstoneNameConflict", err)
	}
}
