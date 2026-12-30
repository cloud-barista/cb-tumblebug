package reconcile

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/cloud-barista/cb-tumblebug/src/core/common"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
	"github.com/cloud-barista/cb-tumblebug/src/core/resource"
	"github.com/cloud-barista/cb-tumblebug/src/kvstore/kvstore"
	"github.com/cloud-barista/cb-tumblebug/src/kvstore/kvtest"
)

func setupReconcileMemoryKv(t *testing.T) {
	t.Helper()
	cleanup := kvstore.SetTestStore(kvtest.NewMemoryStore())
	t.Cleanup(cleanup)
}

func TestVNetReconcileFailedClearsDeletionRequestedAtOnAutoManagedRestore(t *testing.T) {
	setupReconcileMemoryKv(t)
	nsId := "ns-rec-auto"
	vNetId := nsId + model.StrSharedResourceName + "aws-test"
	vNetKey := common.GenResourceKey(nsId, model.StrVNet, vNetId)

	vNet := model.VNetInfo{
		ResourceType:        model.StrVNet,
		Id:                  vNetId,
		Name:                vNetId,
		Uid:                 "uid-vnet-auto",
		CspResourceId:       "vpc-1",
		CspResourceName:     "sp-vnet-1",
		ConnectionName:      "aws-test",
		Status:              model.NetworkStatusFailed,
		SystemMessage:       "previous deletion failure",
		DeletionRequestedAt: "2026-12-22T02:00:00Z",
	}
	model.SetCondition(&vNet.Conditions, model.ConditionReady, model.ConditionFalse, model.ReasonDeletionFailed, "CSP dependency")
	raw, err := json.Marshal(vNet)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	if err := kvstore.Put(vNetKey, string(raw)); err != nil {
		t.Fatalf("kvstore.Put failed: %v", err)
	}

	status := model.CspResourceStatusResponse{
		AllList: model.SpiderAllList{
			MappedList: []model.SpiderNameIdSystemId{
				{NameId: "sp-vnet-1", SystemId: "vpc-1"},
			},
		},
	}

	r := &VNetReconciler{}
	if _, err := r.Reconcile(context.Background(), nsId, vNetId, &status); err != nil {
		t.Fatalf("Reconcile failed: %v", err)
	}

	kv, exists, err := kvstore.GetKv(vNetKey)
	if err != nil || !exists {
		t.Fatalf("expected vNet record to exist: exists=%v err=%v", exists, err)
	}
	var got model.VNetInfo
	if err := json.Unmarshal([]byte(kv.Value), &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if got.Status != model.NetworkStatusAvailable {
		t.Errorf("Status = %q, want %q", got.Status, model.NetworkStatusAvailable)
	}
	if got.DeletionRequestedAt != "" {
		t.Errorf("DeletionRequestedAt = %q, want empty string after restore", got.DeletionRequestedAt)
	}

	cspName, err := resource.GetCspResourceName(nsId, model.StrVNet, vNetId)
	if err != nil {
		t.Fatalf("GetCspResourceName failed after restore: %v", err)
	}
	if cspName != "sp-vnet-1" {
		t.Errorf("GetCspResourceName = %q, want %q", cspName, "sp-vnet-1")
	}
}

func TestVNetReconcileFailedPreservesStickyUserTombstone(t *testing.T) {
	setupReconcileMemoryKv(t)
	nsId := "ns-rec-user"
	vNetId := "user-vnet-1"
	vNetKey := common.GenResourceKey(nsId, model.StrVNet, vNetId)
	const ts = "2026-12-22T02:00:00Z"

	vNet := model.VNetInfo{
		ResourceType:        model.StrVNet,
		Id:                  vNetId,
		Name:                vNetId,
		Uid:                 "uid-vnet-user",
		CspResourceId:       "vpc-user-1",
		CspResourceName:     "sp-vnet-user-1",
		ConnectionName:      "aws-test",
		Status:              model.NetworkStatusFailed,
		DeletionRequestedAt: ts,
	}
	model.SetCondition(&vNet.Conditions, model.ConditionReady, model.ConditionFalse, model.ReasonDeletionFailed, "CSP dependency")
	raw, _ := json.Marshal(vNet)
	_ = kvstore.Put(vNetKey, string(raw))

	status := model.CspResourceStatusResponse{
		AllList: model.SpiderAllList{
			MappedList: []model.SpiderNameIdSystemId{
				{NameId: "sp-vnet-user-1", SystemId: "vpc-user-1"},
			},
		},
	}

	r := &VNetReconciler{}
	if _, err := r.Reconcile(context.Background(), nsId, vNetId, &status); err != nil {
		t.Fatalf("Reconcile failed: %v", err)
	}

	kv, exists, _ := kvstore.GetKv(vNetKey)
	if !exists {
		t.Fatal("expected vNet record to remain")
	}
	var got model.VNetInfo
	if err := json.Unmarshal([]byte(kv.Value), &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if got.Status != model.NetworkStatusFailed {
		t.Errorf("Status = %q, want %q", got.Status, model.NetworkStatusFailed)
	}
	if got.DeletionRequestedAt != ts {
		t.Errorf("DeletionRequestedAt = %q, want %q", got.DeletionRequestedAt, ts)
	}
}

func TestRDBMSReconcileFailedClearsDeletionRequestedAtOnAutoManagedRestore(t *testing.T) {
	setupReconcileMemoryKv(t)
	nsId := "ns-rec-rdbms"
	rdbmsId := nsId + model.StrSharedResourceName + "aws-test"
	rdbmsKey := common.GenResourceKey(nsId, model.StrRDBMS, rdbmsId)

	rdbms := model.RDBMSInfo{
		ResourceType:        model.StrRDBMS,
		Id:                  rdbmsId,
		Name:                rdbmsId,
		Uid:                 "uid-rdbms-auto",
		CspResourceId:       "rdbms-1",
		CspResourceName:     "sp-rdbms-1",
		ConnectionName:      "aws-test",
		Status:              model.ResourceStatusFailed,
		SystemMessage:       "previous deletion failure",
		DeletionRequestedAt: "2026-12-22T02:00:00Z",
	}
	model.SetCondition(&rdbms.Conditions, model.ConditionReady, model.ConditionFalse, model.ReasonDeletionFailed, "CSP dependency")
	raw, _ := json.Marshal(rdbms)
	_ = kvstore.Put(rdbmsKey, string(raw))

	status := model.CspResourceStatusResponse{
		AllList: model.SpiderAllList{
			MappedList: []model.SpiderNameIdSystemId{
				{NameId: "sp-rdbms-1", SystemId: "rdbms-1"},
			},
		},
	}

	r := &RDBMSReconciler{}
	if _, err := r.Reconcile(context.Background(), nsId, rdbmsId, &status); err != nil {
		t.Fatalf("Reconcile failed: %v", err)
	}

	kv, exists, _ := kvstore.GetKv(rdbmsKey)
	if !exists {
		t.Fatal("expected RDBMS record to exist")
	}
	var got model.RDBMSInfo
	if err := json.Unmarshal([]byte(kv.Value), &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if got.Status != model.ResourceStatusAvailable {
		t.Errorf("Status = %q, want %q", got.Status, model.ResourceStatusAvailable)
	}
	if got.DeletionRequestedAt != "" {
		t.Errorf("DeletionRequestedAt = %q, want empty string after restore", got.DeletionRequestedAt)
	}
}
