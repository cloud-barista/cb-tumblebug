# Storage Status Management

## 1. Overview

This document describes the status (lifecycle) management system for CB-Tumblebug storage resources:
**Object Storage**.

The system adopts the **Kubernetes Conditions pattern**, where `Conditions` are the source of truth
and `Status` is derived from them. Each resource carries a `Conditions` array and a `Status` string
field. A `SystemMessage` field provides human-readable error details on failure.

This is the same pattern used by [network resources](network-status-management.md) (VNet, Subnet, VPN).
Status constants share a common `ResourceStatus*` base defined in `model/condition.go`, with
domain-specific aliases (`StorageStatus*`) for storage resources.

### 1.1. Applicable Resources

| Resource       | Model File               | Resource File               | Conditions | Derive Function               |
| -------------- | ------------------------ | --------------------------- | :--------: | ----------------------------- |
| Object Storage | `model/objectStorage.go` | `resource/objectStorage.go` |     ✓      | `DeriveObjectStorageStatus()` |

### 1.2. Key Design Decisions

- **Status is derived, not set directly.** All status transitions go through `SetCondition()` + `DeriveObjectStorageStatus()`.
- **Failed states are explicit.** When an API call fails, the resource transitions to `Failed` with a `Reason` indicating the failed operation (e.g., `CreationFailed`, `DeletionFailed`). This prevents resources from being stuck in transitional states like `Creating` or `Deleting`.
- **Labels do not carry status.** Following Kubernetes practice, `sys.status` is not stored in Labels. Status is queried from the resource object itself.
- **Status constants use domain aliases.** `StorageStatus*` constants are aliases of the common `ResourceStatus*` base, defined in `model/condition.go`. This allows each domain to extend independently while sharing a common source of truth.
- **No Register/Deregister.** Unlike network resources, storage resources do not support Register/Deregister operations. The `StorageStatus*` set intentionally excludes `Registering` and `Deregistering` states.

### 1.3. Architecture Overview

CB-Tumblebug separates namespaced Object Storage **Control Plane** operations (bucket CRUD, CORS, versioning, `/objectStorage/support` capability discovery, `HEAD` metadata, and Presigned URL issuance) from **Data Plane** object transfers so clients upload and download objects directly with each CSP.

```mermaid
flowchart TB
    subgraph CP["Control Plane: Namespaced Self-Managed Object Storage API (Legacy Proxy Removed)"]
        direction LR
        Client["Client<br/>(CLI / MapUI / SDK)"] --> A2["CSP Feature Discovery<br/>GET /objectStorage/support"]
        Client --> A1["Bucket, CORS & Versioning<br/>/ns/{nsId}/resources/objectStorage"]
        Client --> A3["Object HEAD (Content-Length)<br/>& Presigned URL API"]

        A2 --> Meta["Tumblebug Meta DB &<br/>CSP Capability Registry"]
        A1 --> Spider["CB-Spider<br/>S3 / Native Adapter"]
        A3 --> Spider
        Spider --> CSPs["10 Multi-Cloud CSPs<br/>AWS, Azure, GCP, Alibaba, Tencent,<br/>IBM, NCP, NHN, KT, OpenStack"]
    end

    subgraph DP["Data Plane: Direct Client-to-CSP Object Transfer (No Tumblebug Proxy)"]
        direction LR
        DC["Client<br/>(Direct PUT / GET)"] -->|"S3 SigV4 Presigned URL"| S3["S3-Compatible CSPs (9)<br/>AWS, GCP, Alibaba, Tencent, IBM,<br/>NCP, NHN, KT, OpenStack"]
        DC -->|"Azure Blob SAS URL<br/>(+ x-ms-blob-type Header)"| AZ["Azure Blob Storage<br/>(Native Blob SAS)"]
    end

    CP -.->|"Issue Standard Presigned URL<br/>(S3 SigV4 / Azure Blob SAS)"| DP
```

---

## 2. Status Values

### 2.1. Storage Status Constants

Defined in `model/condition.go` as aliases of `ResourceStatus*`:

| Constant                 | Value         | Object Storage | Description                            |
| ------------------------ | ------------- | :------------: | -------------------------------------- |
| `StorageStatusAvailable` | `"Available"` |       ✓        | Resource is ready and usable           |
| `StorageStatusCreating`  | `"Creating"`  |       ✓        | Create operation in progress           |
| `StorageStatusDeleting`  | `"Deleting"`  |       ✓        | Delete operation in progress           |
| `StorageStatusFailed`    | `"Failed"`    |       ✓        | Operation failed; see Condition Reason |
| `StorageStatusUnknown`   | `"Unknown"`   |       ✓        | No Condition data available            |

---

## 3. Conditions

### 3.1. Condition Structure

```go
type Condition struct {
    Type               ConditionType   `json:"type"`
    Status             ConditionStatus `json:"status"`             // "True", "False", "Unknown"
    Reason             string          `json:"reason,omitempty"`   // Machine-readable CamelCase
    Message            string          `json:"message,omitempty"`  // Human-readable detail
    LastTransitionTime string          `json:"lastTransitionTime,omitempty"`
}
```

### 3.2. Condition Types

| Type     | Object Storage | Description                                     |
| -------- | :------------: | ----------------------------------------------- |
| `Ready`  |       ✓        | Whether the resource itself is usable           |
| `Synced` |       ✓        | Whether the resource is in sync with CSP/Spider |

Object Storage does not use the `ChildrenReady` condition (no child resources).

### 3.3. Reason Constants

**Ready condition**

| Reason           | Used By        | Situation                                                                                                        |
| ---------------- | -------------- | ---------------------------------------------------------------------------------------------------------------- |
| `Creating`       | Object Storage | Creation in progress                                                                                             |
| `CreationFailed` | Object Storage | Creation failed                                                                                                  |
| `Deleting`       | Object Storage | Deletion in progress                                                                                             |
| `DeletionFailed` | Object Storage | Deletion failed                                                                                                  |
| `Available`      | Object Storage | Operational                                                                                                      |
| `Restored`       | Object Storage | Status restored to Available by Reconcile after `DeletionFailed` when the CSP bucket is confirmed to still exist |

**Synced condition**

| Reason                | Situation                                                               |
| ---------------------- | ------------------------------------------------------------------------ |
| `Creating`             | Sync not yet established                                                 |
| `Available` / `InSync` | Resource is in sync with CSP                                             |
| `CspResourceMissing`   | TB + Spider metadata exist, but the CSP bucket is gone                   |
| `SpMetaMissing`        | TB metadata exists and the CSP bucket is alive, but Spider lost its IID  |
| `TbMetaOnly`           | Bucket absent from both Spider and the CSP — ghost metadata              |

See `docs/feature_guide/resource-reconciliation.md` for the full diagnostic state matrix; this table only lists the Reasons, not the actions taken for each.

---

## 4. State Transitions

### 4.1. Object Storage State Transitions

Object Storage resources are created and deleted via the Spider S3-compatible API.
They do not support Register/Deregister operations.

```mermaid
flowchart LR
    S1(( )) -->|Create| Creating
    Creating -->|OK| Available
    Creating -->|Fail| FC["Failed<br/>(CreationFailed)"]
    FC -.->|"Delete / Prune"| Cleanup(["(cleanup)"])

    Available -->|Delete| Deleting
    Deleting -->|OK| Removed(["(removed)"])
    Deleting -->|Fail| FD["Failed<br/>(DeletionFailed)"]
    FD -.->|"Auto / Manual Reconcile<br/>(Restore if CSP Alive)"| Available
    FD -.->|"Reconcile & Prune<br/>(If CSP Missing)"| Cleanup
```

**Object Storage failure points handled:**

| Function              | Failure Point                               | Condition Set                  |
| --------------------- | ------------------------------------------- | ------------------------------ |
| `CreateObjectStorage` | Spider PUT retries exhausted (409 Conflict) | `Ready=False / CreationFailed` |
| `CreateObjectStorage` | Spider PUT fails (non-conflict error)       | `Ready=False / CreationFailed` |
| `CreateObjectStorage` | Spider GET after PUT fails                  | `Ready=False / CreationFailed` |
| `DeleteObjectStorage` | Spider DELETE retries exhausted             | `Ready=False / DeletionFailed` |

---

## 5. Conditions Transitions by Operation

### 5.1. Create

| Phase   | Ready                      | Synced               | Status      |
| ------- | -------------------------- | -------------------- | ----------- |
| Start   | `False` / `Creating`       | `False` / `Creating` | `Creating`  |
| Success | `True` / `Available`       | `True` / `Available` | `Available` |
| Failure | `False` / `CreationFailed` | unchanged            | `Failed`    |

On failure, `SystemMessage` is set with the error detail and the resource is persisted to kvstore
so that the Failed state is durable.

### 5.2. Delete

| Phase   | Ready                      | Synced    | Status     |
| ------- | -------------------------- | --------- | ---------- |
| Start   | `False` / `Deleting`       | unchanged | `Deleting` |
| Success | (resource removed)         |           |            |
| Failure | `False` / `DeletionFailed` | unchanged | `Failed`   |

On failure, `SystemMessage` is set with the error detail and the resource is persisted to kvstore.

### 5.3. Reconcile

Reconcile is **non-destructive diagnosis only** — it never deletes metadata or calls a
destructive Spider API. It is implemented by `ObjectStorageReconciler`
(`src/core/reconcile/objectStorageReconcile.go`), using the shared `GetResourceSyncState`
helper (`src/core/resource/common.go`) as VNet and RDBMS do, then setting `Ready`/`Synced`
directly via `SetCondition` and recomputing `Status` via `DeriveObjectStorageStatus`. See
`docs/feature_guide/resource-reconciliation.md` for the full design, including why
Reconcile must never call Spider `DELETE`.

| Scenario                            | Metadata           | CSP bucket    | Synced Reason set        | Result                                                                       |
| ------------------------------------ | ------------------- | ------------- | -------------------------- | ------------------------------------------------------------------------------ |
| Healthy                             | exists / `Available` | exists        | `InSync`                  | unchanged                                                                     |
| Never created / Orphaned metadata   | exists              | missing (404) | `CspResourceMissing`      | `Status=Failed`, **metadata preserved** — only `Prune` (a separate, explicit `POST .../reconcile/prune` call) removes it |
| Spider lost its IID, CSP still alive | exists              | exists        | `SpMetaMissing`           | `Synced=False/SpMetaMissing`; `Status` left as-is (not forced to `Failed`)     |
| **Stuck in terminal-failure state (auto-managed)** | `Failed(DeletionFailed)` | exists | `Available` (restored) | `Ready=True/Restored` (previous failure kept in the message), `Status=Available` |
| **Stuck in terminal-failure state (user-owned)** | `Failed(DeletionFailed)` | exists | `NoActionNeeded` (sticky) | `Ready`/`Status` unchanged — recovery path is **TBD** (`PUT .../restore` isn't wired up for Object Storage yet, see Open Items in resource-reconciliation.md); see Restore guard |
| Spider transient outage             | any                 | 5xx / network | (none)                    | error returned, status unchanged                                             |

**Restore guard:** Status is restored to `Available` only when the CSP bucket is
confirmed to exist AND `ConditionReady` is `False` with `Reason` in
`{DeletionFailed, DeregisterFailed}` (`model.ShouldRestoreToAvailable`), AND — for
`DeletionFailed` specifically — the object storage is auto-managed
(`IsAutoManagedResource`: shared-name prefix or `sys.purpose=infra-dynamic` label). A
user-owned bucket's `DeletionFailed` tombstone is sticky and does **not** auto-restore.
Recovery path is **TBD** — `PUT .../restore` exists generically (`RestRestoreResource`)
but isn't yet wired up for Object Storage; see Open Items in resource-reconciliation.md.
`CreationFailed` and in-flight states are intentionally excluded.

**Auto-trigger after delete failure:** When `DeleteObjectStorage` fails, it marks the
resource `Failed(DeletionFailed)` and returns the error — it never calls `kvstore.Delete`
or Spider `DELETE`. The REST handler (`RestDeleteObjectStorage`,
`src/interface/rest/server/resource/objectStorage.go`) then calls
`reconcile.GetManager().RunReconcile(...)` **once**, immediately after the failure is
persisted, matching VNet's pattern — this runs the same diagnose-and-restore-if-applicable
check as the on-demand `PUT .../reconcile` endpoint (`ObjectStorageReconciler.reconcileFailed`).
The original delete error is still returned to the caller unchanged; the auto-reconcile is
opportunistic and any error from it is logged at WARN level only. There is no internal
retry loop or background scheduler.

**Cleaning up orphaned metadata:** Reconcile only diagnoses `CspResourceMissing`; actually
removing that metadata requires a separate, explicit `POST /ns/{nsId}/resources/objectStorage/reconcile/prune`
call (`PruneObjectStorages`), which only touches items whose `ConditionSynced.Reason == CspResourceMissing`.

---

## 6. Status Derivation

> [!IMPORTANT]
> **Never assign `Status` directly, in any code path.** A reconciler or resource function that sets `Status` independently of `Ready` can silently mark a resource `Available` (or any other value) that Conditions don't actually support. This exact mistake (`ApplySyncState` setting `Status` regardless of `Ready`) let sticky, non-restorable deletion tombstones silently heal back to `Available` before it was fixed. Always: update `Ready`/`Synced` via `SetCondition()`, then recompute `Status = DeriveObjectStorageStatus(Conditions)`.

Status is never set directly. It is always computed by `DeriveObjectStorageStatus()` after Conditions are updated.

### 6.1. DeriveObjectStorageStatus

```go
func DeriveObjectStorageStatus(conditions []Condition) string
```

| Ready.Status     | Ready.Reason | Result      |
| ---------------- | ------------ | ----------- |
| `Unknown` or nil | —            | `Unknown`   |
| `False`          | `Creating`   | `Creating`  |
| `False`          | `Deleting`   | `Deleting`  |
| `False`          | (other)      | `Failed`    |
| `True`           | —            | `Available` |

Object Storage does not support `Registering` or `Deregistering` states.

---

## 7. Relationship to Network Status Management

Storage and network resources share the same Conditions infrastructure:

| Shared Component   | Location             | Description                                              |
| ------------------ | -------------------- | -------------------------------------------------------- |
| `Condition` struct | `model/condition.go` | Same struct for all resource domains                     |
| `SetCondition()`   | `model/condition.go` | Same function for updating conditions                    |
| `GetCondition()`   | `model/condition.go` | Same function for reading conditions                     |
| `ResourceStatus*`  | `model/condition.go` | Common base constants shared by all domains              |
| Reason constants   | `model/condition.go` | `Creating`, `CreationFailed`, etc. shared across domains |

Domain-specific differences:

| Aspect          | Network (`NetworkStatus*`)                      | Storage (`StorageStatus*`) |
| --------------- | ----------------------------------------------- | -------------------------- |
| Status values   | 7 (includes Registering, Deregistering)         | 5 (no Register/Deregister) |
| Condition types | Ready, Synced, ChildrenReady                    | Ready, Synced              |
| Operations      | Create, Delete, Register, Deregister, Reconcile | Create, Delete, Reconcile  |

---

## 8. Implementation Files

| File                                 | Contents                                                                                                      |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------- |
| `src/core/model/condition.go`        | `Condition` struct, `ResourceStatus*` base constants, `StorageStatus*` aliases, `DeriveObjectStorageStatus()` |
| `src/core/model/objectStorage.go`    | `ObjectStorageInfo.Conditions []Condition`, `ObjectStorageInfo.SystemMessage string`                          |
| `src/core/resource/objectStorage.go` | Conditions transitions for `CreateObjectStorage`, `DeleteObjectStorage`, `PruneObjectStorages` |
| `src/core/reconcile/objectStorageReconcile.go` | `ObjectStorageReconciler` — the `Reconcile`/`ReconcileAll` entry points used by `PUT .../reconcile` |
