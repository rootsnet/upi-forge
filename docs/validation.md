# 사전 검증

**한국어** | [English](validation.en.md)

UPI Forge는 노드가 다른 클러스터에 참여하거나 이전 클러스터의 인증서로
설치되는 일을 방지하기 위해 단계별 검증을 수행합니다. 아래에서 검사 시점과
실패 시 조치, 생략할 수 있는 검사를 확인하세요.

## 한눈에 보기

| 검증 | 시점 | 건너뛰기 |
|---|---|---|
| hostname 도메인 일치 | ignition / iso / boot | 불가 |
| DNS 정방향/역방향 등록 | ignition | `--skip-dns-check` |
| 클러스터 사전 점검(`oc` 로그인 대상) | `prepare` / `ignition` | `prepare`는 점검 실패 시 버전을 지정한 경우에만 계속 |
| 산출물 출처 — 정적 검사 | iso | 불가 |
| 산출물 출처 — MCS 인증서 대조 | iso | `--skip-ca-check` |
| ISO URL 접근 확인 | boot / live-boot | `--skip-iso-check` |

## 1. hostname 도메인 일치 (ignition · iso · boot)

`nodes.csv`의 `hostname`이 FQDN이면 `cluster.domain`에 속해야 합니다.
아래는 다른 클러스터의 노드가 포함된 경우의 출력 예시입니다.

```text
오류: 노드 hostname 검증에 실패했습니다 (1건):
선택 pathset: baremetal-example
읽은 파일: /opt/upi-forge/configs/pathsets/baremetal-example/nodes.csv
노드 hostname의 도메인이 클러스터 도메인과 다릅니다: worker4.other.example.com (cluster.domain: mycluster.example.com) — 다른 클러스터의 nodes.csv이거나 cluster.domain 설정이 잘못됐을 수 있습니다
```

**검사 이유**: 다른 클러스터의 노드도 DNS에 정상 등록되어 있으면 DNS 검증을
통과할 수 있습니다. 도메인 검사는 대상 노드와 다른 클러스터의 MCS 주소와
인증서가 Ignition에 포함되는 것을 방지합니다.

**대처**: 오류에 표시된 pathset과 파일 경로를 보고, 잘못된 pathset이
선택된 것인지(`--pathset`/`pathsets.active`) CSV 내용이 오래된 것인지
확인해 바로잡습니다. 짧은 hostname(점 없는 이름)은 이 검사의 대상이
아닙니다. `cluster.apiURL`을 재정의한 경우에도 그 호스트는
`cluster.domain` 소속이어야 합니다.

## 2. DNS 등록 검증 (ignition)

짧은 노드 이름에는 `cluster.domain`을 붙여 조회합니다. FQDN은 그대로 사용합니다.

- **정방향(A)**: 응답한 각 서버의 결과에 `nodes.csv`의 IP가 있어야 합니다.
  레코드가 없거나 기대한 IP가 없으면 실패합니다. 서버 오류 응답(예: SERVFAIL)이나
  응답한 서버가 하나도 없는 경우에도 실패합니다.
- **역방향(PTR)**: 노드 IP로 조회한 이름 목록에 기대한 FQDN이 없으면
  실패합니다. PTR 레코드가 없으면 그 사실을 표시하고, 조회 자체가 실패하면
  경고한 뒤 해당 서버의 역방향 검사를 건너뜁니다.

`ignition`은 `network.dns`에 지정한 서버에 직접 질의합니다. bastion의
`/etc/hosts`나 검색 도메인은 사용하지 않습니다.

**대처**: 오류가 발생한 노드의 A 레코드와 PTR 레코드를 확인하세요.
모든 노드의 오류를 한 번에 표시하므로 함께 수정한 뒤 다시 실행할 수 있습니다.
DNS를 아직 준비할 수 없는 검증 환경에서만 `--skip-dns-check`를 쓰세요.
`network.source: copy`이고 `network.dns`가 없으면 경고 후 자동으로
건너뜁니다.

## 3. 클러스터 사전 점검 (prepare · ignition)

두 명령 모두 현재 `oc` 로그인 대상이 `cluster.apiURL`과 일치하는지 확인하고
`/readyz`로 클러스터가 응답하는지 점검합니다.

- `ignition`은 점검에 실패하면 파일을 생성하지 않고 중단합니다.
- `prepare`는 점검을 통과하면 클러스터의 버전을 조회합니다. 지정한
  `cluster.version`과 조회한 버전이 다르면 중단합니다. 버전이 일치하거나
  별도로 지정하지 않았으면 대상 클러스터의 릴리스 이미지와 미러 설정을 조회합니다.
- `prepare`에서 사전 점검에 실패해도 `cluster.version`을 지정했다면
  클러스터 미러 설정을 사용하지 않고 지정한 버전과 레지스트리 경로로
  진행합니다. 버전을 지정하지 않았으면 중단합니다.

**대처**: `oc whoami --show-server`의 결과를 확인하세요. 필요하면 대상
클러스터에 다시 로그인하거나 `UPI_FORGE_CONFIG`로 올바른 설정을 선택하세요.
[이미지와 미러 선택](configuration.md#릴리스-이미지와-미러-선택)도 참고하세요.

## 4. 산출물 출처 검증 (iso)

`iso`는 기존 `<hostname>.ign`이 대상 노드와 클러스터에 맞는지 확인합니다.

**정적 검사** (항상 수행, 건너뛸 수 없음):

- Ignition 안의 `/etc/hostname` 값이 대상 노드와 일치
- Ignition 안의 MCS 주소가 현재 설정과 일치
- MCS 병합 항목과 CA 항목이 각각 하나이며 인증서 형식이 유효한지 확인

**MCS 인증서 대조**:

현재 클러스터의 MCS 인증서와 Ignition에 포함된 인증서의 CA 지문을
비교합니다. 같은 도메인으로 클러스터를 재구축해 CA가 바뀐 경우에도
이전 클러스터의 산출물을 구분할 수 있습니다.

```text
오류: 기존 Ignition의 MCS CA가 현재 클러스터와 다릅니다: ... — 클러스터가 재구축되었을 수 있습니다. 기존 산출물(<hostname>.ign/.yaml/.iso)을 삭제하고 `upi-forge ignition`부터 다시 실행하세요
```

**대처**: 해당 노드의 기존 산출물을 작업 디렉터리 밖으로 옮긴 뒤
`ignition`부터 다시 실행하세요. `iso` 단계에서 MCS에 접근할 수 없는 경우
`--skip-ca-check`로 **인증서 대조만** 생략할 수 있습니다. 정적 검사는
항상 수행합니다.

## 5. ISO URL 접근 확인 (boot · live-boot)

`boot`와 `live-boot`는 실행 호스트에서 ISO 파일의 앞부분을 요청합니다
(`GET`, `Range: bytes=0-1023`). HTTP 200 또는 206이면 통과합니다.
이 검사는 iDRAC에서 실제로 ISO를 읽을 수 있는지까지 확인하지는 않습니다.

실행 호스트에서만 접근이 제한되고 iDRAC에서 접근 가능함을 확인한 경우
`upi-forge boot --skip-iso-check`처럼 사전 확인을 생략할 수 있습니다.

## 덮어쓰기 금지

- 같은 이름의 `<hostname>.ign` 또는 `<hostname>.iso`가 있으면 해당 파일의
  생성 작업을 중단합니다. 다시 만들려면 기존 파일을 작업 디렉터리 밖으로
  옮긴 뒤 실행하세요.
- `<hostname>.yaml`(NMState)은 내용이 같을 때만 재사용합니다. 내용이 다르면
  중단합니다.
