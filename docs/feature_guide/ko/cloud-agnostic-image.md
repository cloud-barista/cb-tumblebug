# 클라우드 종속성 없는 이미지 (Cloud-Agnostic Image)

CB-Tumblebug를 활용한 CSP 비종속적 자동화 커스텀 이미지 생성 종합 가이드

## 📑 목차

1. [개요](#개요)
2. [주요 기능](#주요-기능)
3. [워크플로우 아키텍처](#워크플로우-아키텍처)
4. [API 레퍼런스](#api-레퍼런스)
5. [커스텀 이미지 관리](#커스텀-이미지-관리)
6. [사용 시나리오](#사용-시나리오)
7. [통합 시험 결과 (CSP 10종)](#통합-시험-결과-csp-10종)

---

## 개요

### Cloud-Agnostic Image란 무엇인가요?

**Cloud-Agnostic Image**는 다중 클라우드 제공자(CSP) 환경에서 커스텀 머신 이미지(스냅샷)를 생성하는 전체 수명 주기를 자동화하는 CB-Tumblebug의 고수준 워크플로우입니다. 단 한 번의 API 호출로 인프라 프로비저닝, 소프트웨어 설치(배포 후 스크립트 실행), 스냅샷 생성, 리소스 정리까지 모두 처리합니다.

### 왜 Cloud-Agnostic Image를 사용해야 하나요?

**기존 문제점:**
- 수동으로 커스텀 이미지를 생성하려면 여러 단계를 거쳐야 합니다: Node 프로비저닝 → 소프트웨어 설치 → 검증 → Node 중지 → 이미지 생성 → Node 삭제.
- 이를 여러 클라우드(AWS, Azure, GCP 등)에 걸쳐 수행하려면 각기 다른 도구와 절차가 필요합니다.
- 타이밍 관리(Node가 준비될 때까지 대기, 이미지가 사용 가능 상태가 될 때까지 대기)가 복잡하고 오류가 발생하기 쉽습니다.

**해결책:**
- **원클릭 자동화(One-Click Automation)**: 인프라와 소프트웨어를 한 번만 정의하면 나머지는 Tumblebug가 알아서 처리합니다.
- **CSP 비종속성(CSP Agnostic)**: 지원되는 모든 클라우드 제공자에서 동일한 방식으로 작동합니다.
- **리소스 효율성(Resource Efficiency)**: 이미지가 안전하게 확보된 후 비용이 많이 드는 컴퓨팅 리소스를 자동으로 정리합니다.

### 핵심 요약

✅ **엔드투엔드 자동화(End-to-End Automation)**: 빈 상태에서 바로 사용할 수 있는 커스텀 이미지 생성까지 단일 요청으로 처리합니다.
✅ **병렬 처리(Parallel Processing)**: 여러 Node(NodeGroup별)에 대한 스냅샷을 동시에 생성합니다.
✅ **스마트 정리(Smart Cleanup)**: 이미지가 "Available(사용 가능)" 상태로 확인된 후에만 임시 Node를 자동으로 종료합니다.
✅ **오류 처리(Error Handling)**: "Refine" 정책을 사용하여 일부 프로비저닝 실패 상황을 유연하게 처리합니다.
✅ **상태 추적(Status Tracking)**: 이미지 생성 진행 상황을 모니터링하고 정리 전에 가용성을 보장합니다.
✅ **CSP 10종 검증(Verified on 10 CSPs)**: Alibaba, AWS, Azure, GCP, IBM, KT, NCP, NHN, OpenStack, Tencent에서 단일 요청으로 이미지를 생성하는 것을 확인했습니다([통합 시험 결과](#통합-시험-결과-csp-10종)).

---

## 주요 기능

### 1. 자동화된 워크플로우

시스템은 엄격하게 순서가 지정된 일련의 작업을 실행합니다:

1. **프로비저닝(Provisioning)**: 사용자의 명세에 따라 임시 Infra(멀티클라우드 인프라)를 생성합니다.
2. **구성(Configuration)**: 배포 후 스크립트(예: `apt install nginx`)를 실행하여 소프트웨어 환경을 설정합니다.
3. **디스크 동기화(Sync)**: 배포 후 스크립트를 실행한 경우 스냅샷 직전에 `sync`를 실행하여, 아직 디스크에 쓰이지 않은 파일이 이미지에서 빠지지 않게 합니다.
4. **스냅샷 생성(Snapshotting)**: 실행 중인 각 Node에 대해 CSP 네이티브 스냅샷 메커니즘을 트리거합니다.
5. **검증(Verification)**: 이미지 상태가 `Available`로 전환될 때까지 상태를 능동적으로 폴링합니다.
6. **정리(Cleanup)**: 불필요한 비용 발생을 방지하기 위해 임시 Infra를 종료합니다(선택 사항이지만 권장됨).

### 2. 병렬 스냅샷 생성

- 각 NodeGroup에서 실행 중인 첫 번째 Node를 식별합니다.
- 서로 다른 클라우드 제공자에 걸쳐 스냅샷 요청을 병렬로 실행합니다.
- API 속도 제한(Rate Limiting)을 방지하기 위해 제공자별 세마포어(Semaphore)를 사용합니다.

### 3. 안전 메커니즘

- **가용 상태 대기(Wait-for-Available)**: 생성된 이미지가 완전히 등록되어 사용 가능한 상태가 될 때까지 소스 Node를 삭제하지 않습니다.
- **부분 실패 처리(Partial Failure Handling)**: 일부 Node의 프로비저닝이 실패하더라도, 성공한 Node들에 대해서는 스냅샷 생성을 계속 진행합니다.
- **정리 보호(Cleanup Protection)**: 스냅샷 생성이 완전히 실패하더라도 좀비 리소스가 남지 않도록 정리 작업을 강제할 수 있습니다.
- **부트스트랩 확인(Bootstrap Gate)**: 배포 후 스크립트가 정상적으로 끝나지 않으면 기본적으로 스냅샷을 만들지 않습니다(`policyOnPostScriptFailure`).
- **삭제 보호(Fail-closed Deletion)**: 커스텀 이미지를 삭제할 때 CSP 측 삭제가 확인되기 전까지 메타데이터를 보존하며, 삭제가 끝나지 않은 이미지는 새 Node 생성에 사용할 수 없습니다.

---

## 워크플로우 아키텍처

### 1. 전체 실행 시퀀스

다음 시퀀스 다이어그램은 사용자, Tumblebug 컴포넌트, 그리고 하부 CB-Spider 계층 간의 상호작용을 보여줍니다.

```mermaid
sequenceDiagram
    actor User
    participant API as Tumblebug API
    participant Infra as Infra Manager
    participant Snap as Snapshot Manager
    participant Spider as CB-Spider
    
    User->>API: POST /buildAgnosticImage
    
    rect rgb(230, 240, 255)
        Note over API,Infra: 1단계: 프로비저닝 (Provisioning)
        API->>Infra: CreateInfraDynamic (Policy="refine")
        Infra->>Spider: Node 생성
        Spider-->>Infra: Node 생성 완료
        Infra-->>API: Infra 정보
        
        API->>Infra: GetInfraStatus
        Infra-->>API: 실행 중인 Node 수
        Note over API,Infra: 배포 후 스크립트 결과 확인 (abort / proceed)
    end
    
    rect rgb(255, 245, 230)
        Note over API,Snap: 2단계: 스냅샷 생성 (Snapshotting)
        API->>Infra: sync (스냅샷 전 디스크 동기화)
        API->>Snap: CreateInfraSnapshot
        
        par NodeGroup별 병렬 처리
            Snap->>Spider: 이미지 생성 (Node 1)
            Snap->>Spider: 이미지 생성 (Node 2)
        end
        
        Spider-->>Snap: Image ID 목록
        Snap-->>API: 스냅샷 결과
    end
    
    rect rgb(255, 255, 230)
        Note over API,Snap: 3단계: 검증 (Verification)
        loop Available 상태 또는 타임아웃까지 반복
            API->>Snap: 이미지 상태 확인
        end
    end
    
    rect rgb(255, 230, 230)
        Note over API,Infra: 4단계: 정리 (Cleanup)
        API->>Infra: DelInfra (종료)
    end
    
    API-->>User: 최종 결과 반환
```

### 2. 스마트 스냅샷 전략

Tumblebug는 대표 Node를 선택하고 제공자별 API 동시성 제한을 관리하여 스냅샷 프로세스를 최적화합니다.

```mermaid
flowchart TD
    Start([스냅샷 프로세스 시작]) --> GetVMs[Infra 내 모든 Node 조회]
    
    subgraph Selection [대상 선택]
        GetVMs --> GroupSG[NodeGroup별 그룹화]
        GroupSG --> FilterRunning[실행 중인 Node 필터링]
        FilterRunning --> SelectOne[NodeGroup별 첫 번째 실행 중인 Node 선택]
    end
    
    subgraph Concurrency [제공자 인식 병렬 처리]
        SelectOne --> GroupProv[제공자별 그룹화]
        
        GroupProv --> AWS[AWS 작업]
        GroupProv --> Azure[Azure 작업]
        GroupProv --> GCP[GCP 작업]
        
        AWS --> SemAWS{세마포어 제한: 3}
        Azure --> SemAzure{세마포어 제한: 3}
        GCP --> SemGCP{세마포어 제한: 3}
    end
    
    SemAWS --> ExecAWS[스냅샷 실행]
    SemAzure --> ExecAzure[스냅샷 실행]
    SemGCP --> ExecGCP[스냅샷 실행]
    
    ExecAWS --> Collect[결과 수집]
    ExecAzure --> Collect
    ExecGCP --> Collect
    
    Collect --> End([결과 반환])
    
    style Selection fill:#e1f5fe
    style Concurrency fill:#fff3e0
    style SelectOne stroke:#d32f2f,stroke-width:2px
```

위 다이어그램은 3개 CSP를 예로 든 것입니다. 세마포어는 요청에 포함된 제공자마다 만들어지며(제공자당 동시 스냅샷 3건), 하나의 요청에 여러 CSP의 NodeGroup을 함께 넣을 수 있습니다.

### 3. 검증 및 정리 로직

시스템은 소스 인프라를 삭제하기 전에 이미지가 실제로 사용 가능한 상태인지 확인합니다.

```mermaid
stateDiagram-v2
    [*] --> SnapshotCreated
    
    state "가용성 대기 (Waiting for Availability)" as Waiting {
        SnapshotCreated --> InitialSleep: 15초 대기
        InitialSleep --> CheckStatus
        
        CheckStatus --> AllAvailable: 예 (모두 사용 가능)
        CheckStatus --> AnyPending: 아니오 (대기 중 존재)
        
        AnyPending --> CheckTimeout: 30분 초과 여부?
        CheckTimeout --> SleepLoop: 아니오
        SleepLoop --> CheckStatus: 10초 대기
        
        CheckTimeout --> TimeoutWarning: 예
    }
    
    AllAvailable --> CleanupDecision
    TimeoutWarning --> CleanupDecision
    
    state "정리 단계 (Cleanup Phase)" as Cleanup {
        CleanupDecision --> TerminateInfra: Cleanup=true
        CleanupDecision --> KeepInfra: Cleanup=false
        
        TerminateInfra --> Result
        KeepInfra --> Result
    }
    
    Result --> [*]
```

대기 상한은 30분입니다. CB-Spider는 이미지 상태를 `Available`과 `Unavailable` 두 가지로만 돌려주므로, Tumblebug이 생성 중인 이미지를 `Creating`으로 구분하여 관리합니다. `Available`, `Failed`, `Deprecated`처럼 더 변하지 않는 상태의 이미지는 CSP를 다시 조회하지 않고, 그 외 상태의 이미지는 조회할 때마다 CSP 상태를 다시 읽어 갱신합니다.

### 상태 전환 및 소요 시간

| 단계 | 설명 | 일반적인 소요 시간 |
|-------|-------------|------------------|
| **Provisioning (프로비저닝)** | Node 생성 및 소프트웨어 설치 | 2 - 10분 |
| **Snapshotting (스냅샷 생성)** | CSP 스냅샷 API 트리거 | 1 - 5분 |
| **Waiting (대기)** | 클라우드 제공자가 이미지를 최종 완료할 때까지 대기 | 5 - 20분 |
| **Cleanup (정리)** | 리소스 종료 및 정리 | 1 - 3분 |

CSP별 실측 값은 [통합 시험 결과](#통합-시험-결과-csp-10종)를 참조하십시오.

### 4. 수명 주기: 한 번 빌드하여 여러 곳에 배포 (Build Once, Deploy Many)

커스텀 이미지가 생성되면 Tumblebug 내에서 재사용 가능한 자산(Asset)이 됩니다. 생성된 `imageId`를 사용하여 동일한 Node 인스턴스를 여러 개 생성할 수 있으므로 빠른 확장(Scale)과 일관된 배포가 가능합니다.

```mermaid
flowchart TD
    subgraph BuildPhase [1단계: 빌드]
        SourceInfra[소스 Infra] -->|스냅샷| CustomImg[커스텀 이미지 / ID: nginx-custom-image-g1]
        SourceInfra -.->|정리| Terminated[종료됨]
    end

    subgraph DeployPhase [2단계: 배포 및 확장]
        CustomImg -->|imageId로 참조| NewInfra1[프로덕션 Infra 1]
        CustomImg -->|imageId로 참조| NewInfra2[프로덕션 Infra 2]
        CustomImg -->|imageId로 참조| ScaleOut[기존 Infra 스케일 아웃]
        
        NewInfra1 --> VM1[Node 인스턴스 1]
        NewInfra1 --> VM2[Node 인스턴스 2]
        NewInfra2 --> VM3[Node 인스턴스 3]
    end
    
    style CustomImg fill:#fff9c4,stroke:#fbc02d,stroke-width:2px
    style BuildPhase fill:#f5f5f5
    style DeployPhase fill:#e3f2fd
```

**재사용 방법:**
빌드 프로세스에서 반환된 `imageId`를 표준 Infra 생성 요청에 그대로 사용하기만 하면 됩니다:

```json
{
  "node": [
    {
      "imageId": "nginx-custom-image-g1",
      "specId": "aws-t3-small",
      "name": "prod-node-01"
    }
  ]
}
```

**커스텀 이미지 기반 배포 시 참고:**
- 커스텀 이미지를 사용하는 NodeGroup에도 `rootDiskType`, `rootDiskSize`가 적용됩니다.
- 삭제를 요청했으나 CSP 측 삭제가 아직 확인되지 않은 이미지는 사용할 수 없으며, 해당 Node 생성은 오류로 끝납니다.

---

## API 레퍼런스

### Agnostic Image 생성

**엔드포인트:** `POST /ns/{nsId}/buildAgnosticImage`

**요청 본문 (Request Body):**
```json
{
  "sourceInfraReq": {
    "name": "build-image-infra",
    "nodeGroups": [
      {
        "nodeGroupSize": "1",
        "name": "base-group",
        "imageId": "ubuntu-22.04",
        "specId": "aws-t3-small"
      }
    ],
    "postScript": {
      "phases": [
        {
          "command": [
            "sudo apt-get update",
            "sudo apt-get install -y nginx"
          ]
        }
      ]
    }
  },
  "snapshotReq": {
    "name": "nginx-custom-image",
    "description": "Ubuntu 22.04 with Nginx pre-installed"
  },
  "cleanupInfraAfterSnapshot": true,
  "policyOnPostScriptFailure": "abort"
}
```

**파라미터:**

| 파라미터 | 타입 | 필수 여부 | 기본값 | 설명 |
|-----------|------|----------|---------|-------------|
| `sourceInfraReq` | object | 예 | - | Node 스펙과 배포 후 스크립트(`postScript`)를 포함한 표준 Infra 생성 요청 |
| `snapshotReq` | object | 예 | - | 생성될 이미지에 대한 구성 정보 (이름, 설명) |
| `cleanupInfraAfterSnapshot` | boolean | 아니오 | `true` | 이미지 생성 성공 후 소스 Infra를 삭제할지 여부 |
| `policyOnPostScriptFailure` | string | 아니오 | `abort` | `abort`: 배포 후 스크립트가 정상적으로 완료되지 않으면 빌드를 실패 처리함. `proceed`: 실패와 무관하게 스냅샷 생성 진행 |

### 이미지 빌드에서의 배포 후 스크립트 (Post-deployment Script)

`sourceInfraReq` 내의 `postScript`는 **이미지에 어떤 내용이 포함될지**를 정의하므로, 이 워크플로우는 이를 부수적인 작업이 아닌 핵심 빌드 단계로 취급합니다:

- **항상 동기식(Synchronous)으로 실행됩니다.** 부트스트랩 결과가 확인되기 전에는 스냅샷이 시작되어서는 안 되므로 이 API에는 `postScriptAsync` 옵션이 없습니다(`sourceInfraReq`에 예전 `postCommandAsync`가 있어도 무시하고 로그에 남깁니다).
- **부트스트랩 실패 시 기본적으로 빌드가 중단됩니다** (`policyOnPostScriptFailure: abort`):
  스냅샷을 생성하지 않으며, 실패 원인이 `message`에 반환되고 `postScriptStatus`가 결과에 그대로 포함됩니다. 이때도 리소스 정리를 위해 `cleanupInfraAfterSnapshot` 설정은 그대로 준수됩니다.
  명령어 실패 여부와 상관없이 의도적으로 이미지를 구우려는 경우에만 `proceed`로 설정하십시오.
- **순차적 단계(Ordered phases)를 지원합니다.** `postScript.phases[]`에 여러 항목을 추가하여 설치 → 구성 → 스냅샷 생성 전 정리(예: `cloud-init clean`, `waagent -deprovision`) 단계를 분리할 수 있으며, 여러 이미지를 한 번에 빌드할 때 서로 다른 NodeGroup을 대상으로 지정할 수도 있습니다.

전체 동작 방식(대상 지정, 타임아웃, 상태 값 등)에 대한 자세한 내용은 [Infra 프로비저닝 → 배포 후 스크립트 (Post-deployment Script)](infra-provisioning.md)를 참조하십시오.

**응답 (Response):** `200 OK`
```json
{
  "namespace": "default",
  "infraId": "build-image-infra",
  "infraStatus": "Terminated",
  "infraCleanedUp": true,
  "totalDuration": "12m45s",
  "message": "Successfully created 1 custom images from Infra build-image-infra and cleaned up infrastructure",
  "snapshotResult": {
    "infraId": "build-image-infra",
    "successCount": 1,
    "failCount": 0,
    "results": [
      {
        "nodeGroupId": "g1",
        "nodeId": "base-group-01",
        "status": "Success",
        "imageId": "nginx-custom-image-g1",
        "imageInfo": { ... }
      }
    ]
  }
}
```

---

## 커스텀 이미지 관리

빌드로 만든 이미지와 CSP에 이미 있던 이미지를 같은 `customImage` 리소스로 관리합니다.

| 작업 | 엔드포인트 | 설명 |
|------|-----------|------|
| 조회 | `GET /ns/{nsId}/resources/customImage`, `GET /ns/{nsId}/resources/customImage/{customImageId}` | 상태, OS, CSP 이미지 ID 확인 |
| 기존 이미지 등록 (단건) | `POST /ns/{nsId}/resources/customImage?option=register` | CSP에 이미 있는 이미지를 `cspResourceId`로 등록 |
| 기존 이미지 등록 (일괄) | `POST /registerCspResources?option=customImage` | 연결(Connection)에 있는 미등록 이미지를 찾아 등록 |
| 등록 해제 | `DELETE /ns/{nsId}/deregisterResource/customImage/{customImageId}` | CSP의 이미지는 그대로 두고 Tumblebug과 CB-Spider의 기록만 제거 |
| 삭제 | `DELETE /ns/{nsId}/resources/customImage/{customImageId}` | CSP의 이미지까지 삭제. CSP 측 삭제가 확인될 때까지 기록을 보존 |

---

## 사용 시나리오

### 1. 골든 이미지 파이프라인 (Golden Image Pipeline)
보안 패치와 컴플라이언스 도구가 사전 설치된 표준화된 "골든 이미지"를 생성합니다.
- **입력**: 기본 OS 이미지 (예: Ubuntu 22.04)
- **배포 후 스크립트**: 보안 강화 스크립트, 모니터링 에이전트 설치
- **출력**: 프로덕션 배포 준비가 완료된 보안 강화 커스텀 이미지

### 2. 애플리케이션 사전 베이킹 (Application Pre-baking)
오토스케일링 그룹의 부팅 시간을 단축하기 위해 복잡한 애플리케이션 스택을 사전에 설치합니다.
- **입력**: 기본 OS
- **배포 후 스크립트**: `docker install`, `git clone app`, `npm install`
- **출력**: 부팅 즉시 트래픽을 처리할 수 있는 애플리케이션 준비 완료 이미지

### 3. 크로스 클라우드 복제 (Cross-Cloud Replication)
(하나의 요청에 여러 CSP의 NodeGroup을 함께 넣을 수 있음)
- 하나의 `BuildAgnosticImage` 요청에 대상 CSP마다 NodeGroup을 하나씩 정의합니다.
- NodeGroup마다 대상 클라우드에 맞는 `specId`와 `imageId`만 지정합니다.
- 한 번의 실행으로 서로 다른 클라우드 전반에 걸쳐 기능적으로 동일한 이미지를 확보합니다(이미지 이름은 `<이름>-<NodeGroup>`).

---

## 통합 시험 결과 (CSP 10종)

2026-10-13에 CSP 10종(Alibaba, AWS, Azure, GCP, IBM, KT, NCP, NHN, OpenStack, Tencent)을 대상으로 이미지 생성부터 재배포까지 전 과정을 시험했습니다. 절차와 상세 결과는 [Cloud-agnostic 이미지 생성, 관리 통합 시험 리포트](../../testing/ko/03-cloud-agnostic-image.md)를 참조하십시오.

| 항목 | 결과 |
|------|------|
| 이미지 생성 (`buildAgnosticImage` 1회, CSP당 1노드, nginx 설치) | 10/10, 1,359초 |
| 생성한 이미지로 인프라 재생성 | 9/10 (KT는 CSP 측 부트 볼륨 생성 오류) |
| 재생성 노드의 외부 HTTP 접속 | 9/9 |
| 정리 후 잔존 이미지, Infra | 0 |

**CSP별 소요 시간 (초):**

| CSP | 이미지 Available (빌드 요청 기준) | 재생성 (요청 → Running) |
|-----|------|------|
| Alibaba | 445 | 40 |
| AWS | 643 | 48 |
| Azure | 435 | 80 |
| GCP | 493 | 68 |
| IBM | 435 | 67 |
| NHN | 540 | 185 |
| OpenStack | 388 | 85 |
| Tencent | 420 | 56 |
| NCP | 403 | 124 |
| KT | 1,277 | 실패 (같은 날 다른 실행에서는 711) |

스냅샷은 빌드 요청 후 약 388초 시점(소스 노드 생성과 부트스트랩 완료 직후)에 요청되었으므로, "이미지 Available − 388"이 CSP별 스냅샷 소요 시간입니다.

---

## GUI 기반 테스트

아래 화면은 AWS, Azure, GCP를 대상으로 한 실행 예시입니다(2025-11).

### 요청 (request)
<img width="1169" height="762" alt="image" src="https://github.com/user-attachments/assets/e42694a2-950f-4b8d-bc0d-168f7a4bfe21" />

<img width="1169" height="762" alt="image" src="https://github.com/user-attachments/assets/b2d84160-a38f-49c7-94b3-40172437d4c4" />

<img width="1169" height="762" alt="image" src="https://github.com/user-attachments/assets/93f967fb-d183-46a4-b758-57c6e321b4b4" />

<img width="1169" height="762" alt="image" src="https://github.com/user-attachments/assets/a1f5e718-2297-4190-a92c-aba2bc47ac83" />

<img width="1169" height="762" alt="image" src="https://github.com/user-attachments/assets/1837d75d-54f7-44d4-94c4-a93c1e2163c0" />

<img width="1169" height="762" alt="image" src="https://github.com/user-attachments/assets/a9a71477-f17f-4579-b2ef-6bc3f5ef8456" />

<img width="1169" height="762" alt="image" src="https://github.com/user-attachments/assets/a74869d3-43df-4c55-a189-437879fb7544" />



### 결과 (result)

<img width="1169" height="762" alt="image" src="https://github.com/user-attachments/assets/e9f32f56-9297-4715-8ebd-be7e9a14e1b4" />

<img width="1259" height="346" alt="image" src="https://github.com/user-attachments/assets/2bf4be70-ef14-4ac2-9b16-6c2579e8c689" />

<img width="1170" height="762" alt="image" src="https://github.com/user-attachments/assets/17ffc077-0eac-45d1-ab91-75abe9e7409d" />

<img width="1241" height="762" alt="image" src="https://github.com/user-attachments/assets/2c9bc80b-bba5-47f7-85b4-e2d0693b36f1" />

<img width="1126" height="762" alt="image" src="https://github.com/user-attachments/assets/72059e89-9b56-43c2-aab0-f1a27add88de" />

<img width="1129" height="762" alt="image" src="https://github.com/user-attachments/assets/4c6acb3d-7213-447b-bf28-148f851800d4" />

<img width="637" height="762" alt="image" src="https://github.com/user-attachments/assets/786e7d36-e0e9-4311-bd5a-f25b565c720c" />

<img width="663" height="762" alt="image" src="https://github.com/user-attachments/assets/a0b73846-df0e-42d4-b013-6a94f08bf070" />

<img width="931" height="762" alt="image" src="https://github.com/user-attachments/assets/beb1396c-0ea8-4ac8-8794-9103537d65cc" />

<img width="931" height="762" alt="image" src="https://github.com/user-attachments/assets/b546138d-5458-4e35-8158-cbc37de8d15e" />

<img width="851" height="762" alt="image" src="https://github.com/user-attachments/assets/9e992eea-9f8f-4db8-9493-b149c86a34c1" />

<img width="850" height="762" alt="image" src="https://github.com/user-attachments/assets/a52cac17-3c9d-47af-b06c-aa2d87b122b4" />
