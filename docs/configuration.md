# 설정 레퍼런스

**한국어** | [English](configuration.en.md)

설정은 공통 설정과 하드웨어 그룹별 설정으로 나뉩니다.

- `upi-forge.yaml` — 클러스터·레지스트리·웹 서버 등 **공통 설정**
- `pathsets/<이름>/` — 하드웨어 그룹별 디스크·네트워크·노드 목록

알 수 없는 설정 키가 있으면 해당 줄 번호와 함께 오류를 표시합니다.

## 경로 해석 규칙

- 설정 파일 안의 상대 경로 → **설정 파일이 있는 디렉터리** 기준
- `workspace.dir` → **현재 작업 디렉터리** 기준 (비우면 실행한 곳)

설정 파일은 한곳(예: `/opt/upi-forge/configs/`)에 두고, 산출물은 별도의
작업 디렉터리에 저장하는 것을 권장합니다.

## upi-forge.yaml

```yaml
cluster:
  domain: "mycluster.example.com"   # worker 노드가 참여할 클러스터 도메인
  apiURL: ""                        # 비우면 https://api.<domain>:6443
  version: ""                       # 비우면 로그인한 클러스터에서 조회
  mcsPort: 22623
```

| 키 | 설명 |
|---|---|
| `cluster.domain` | 노드 도메인 검증과 MCS 주소에 사용할 클러스터 도메인 |
| `cluster.apiURL` | 대상 API 주소. 호스트는 `cluster.domain`에 속해야 합니다. |
| `cluster.version` | 준비할 릴리스 버전. 생략하면 `prepare`가 클러스터에서 조회합니다. |
| `registry.pullSecret` | 릴리스 이미지를 가져올 때 사용할 pull secret 파일 경로. **저장소에 커밋하지 마세요.** |
| `registry.registry` | 인터넷 연결 환경에서는 `quay.io`, 폐쇄망(disconnected)에서는 미러 레지스트리 경로(예: `mirror.example.com/ocp4`) |
| `webServer.url`, `webServer.path` | ISO와 rootfs를 게시할 HTTP 또는 HTTPS 서버 주소와 경로 |
| `workspace.*` | 작업 디렉터리와 산출물 이름. `prepare`는 `tmpDir` 전체를 삭제하므로 작업 디렉터리 안의 전용 하위 경로를 지정하세요. |
| `pathsets.active` | 작업할 하드웨어 그룹. 전역 옵션 `--pathset`으로 이번 실행에만 다른 그룹을 선택할 수 있습니다. |
| `redfish.*` | iDRAC 연결 및 대기 시간 설정. `tlsVerify: false`는 서버 인증서 검증을 건너뜁니다. |
| `tools.*` | 외부 명령 경로. `coreosInstaller`를 비우면 `prepare`가 추출한 파일을 사용합니다. |
| `logger.debug` | `true`이면 외부 명령과 인자, Redfish 요청 메서드와 URL을 출력합니다. 이번 실행에만 켜려면 전역 옵션 `--debug`를 사용하세요. |

### 릴리스 이미지와 미러 선택

`prepare`는 현재 `oc` 로그인 대상이 `cluster.apiURL`과 일치하고 클러스터가
응답하면 클러스터의 버전과 릴리스 이미지(`status.desired.image`)를 조회합니다.
설정한 `cluster.version`이 조회한 버전과 다르면 중단합니다.

- 다이제스트로 지정한 이미지에는 IDMS·ICSP, 태그로 지정한 이미지에는 ITMS
  규칙을 적용합니다. 미러가 여러 개면 순서대로 시도하고, `NeverContactSource`
  정책이 적용되면 원본 레지스트리에 요청하지 않습니다.
- 미러 설정을 정상적으로 읽었지만 일치하는 규칙이 없으면 이미지 주소를
  그대로 사용합니다. 이미 미러 주소인 경우에도 같은 기준을 적용합니다.
- 클러스터를 확인할 수 없으면 `cluster.version`을 지정한 경우에만 해당 버전과
  레지스트리 설정으로 진행합니다. 다른 클러스터의 미러 규칙은 사용하지 않습니다.

클러스터 미러 설정을 사용할 수 없고 일치하는 규칙도 없으면, 알려진 원본
이미지 주소를 `registry.registry` 아래의 `openshift/release-images`(릴리스)
또는 `openshift/release`(`machine-os-images`) 경로로 변환합니다.
실제 조회 주소는 `upi-forge --debug prepare`로 확인하세요.

## pathset.yaml

하드웨어 그룹 하나의 설정입니다. **같은 그룹의 노드는 디스크 by-path와
NIC 구성이 동일**해야 합니다. 디렉터리 이름과 `name`이 일치해야 합니다.

```yaml
name: "baremetal-example"
description: "베어메탈 / iDRAC10 / NIC 본딩 / NVMe RAID1"

iso:
  useRootfs: false        # 기본 ISO 모드 (--full/--rootfs로 일시 변경)

disk:
  osDisk: "/dev/disk/by-path/pci-0000:3c:00.0-nvme-1"   # 실측값

butane: "baremetal-example.bu"   # 선택: 추가 디스크/RAID 등

network:
  source: "generate"      # generate | copy
  gateway: "192.0.2.1"
  prefixLength: 24
  dns: ["192.0.2.10", "192.0.2.11"]
  bonding: true
  bond:
    name: "bond0"
    mode: "active-backup"
    primary: "eno1np0"
    standby: "eno2np1"
    miimon: 100

bmc:
  type: "idrac10"           # 생략 시 idrac10이며, idrac9도 지원합니다.
  samePassword: false       # true면 공통 비밀번호를 한 번만 입력
  parallel: 0               # 0 또는 1이면 순차 실행, 2 이상이면 동시 처리 상한
```

| 키 | 설명 |
|---|---|
| `disk.osDisk` | OS 설치 디스크의 전체 by-path. 라이브 부팅으로 `-nvme-1` 등의 접미사까지 확인하세요. |
| `disk.raid` | 추가 데이터 디스크로 구성할 소프트웨어 RAID 배열 목록(선택). [데이터 RAID](#diskraid-선택-데이터-raid) 참고 |
| `butane` | 노드별 Ignition에 병합할 Butane 파일 경로(선택) |
| `network.source` | `generate`는 CSV와 네트워크 설정으로 고정 IPv4 NMState를 생성합니다. `copy`는 직접 작성한 `network-yaml/<hostname>.yaml`을 사용합니다. |
| `network.dns` | 노드와 `ignition`의 DNS 검증에 사용할 서버 목록. `copy` 모드에서 생략하면 DNS 검증을 건너뜁니다. |
| `network.bonding` | `true`이면 `bond.primary`와 `bond.standby`로 active-backup 본딩을 구성합니다. `false`이면 `activeNIC`만 사용합니다. |
| `bmc.type` | 관리 컨트롤러 종류: `idrac10`(기본값) 또는 `idrac9` |
| `bmc.samePassword` | 모든 대상 노드에 공통 비밀번호 사용 여부. 기본값은 `false`입니다. |
| `bmc.parallel` | 동시에 처리할 최대 노드 수. 생략하거나 `0` 또는 `1`이면 순차 실행합니다. |

### BMC

`boot`, `live-boot`, `eject`, `inventory`는 `bmc.type`에 맞는 드라이버를
사용합니다. `eject --address`로 한 대를 직접 지정할 때는 `--bmc-type`으로
선택하세요(기본값 `idrac10`).

**장비별 차이**

- iDRAC10은 PowerEdge R670에서 검증했습니다. iDRAC9 드라이버는 실제 장비에서
  사용한 스크립트를 기반으로 구현했지만, Go 드라이버 자체는 아직 실제 장비에서
  검증하지 않았습니다. iDRAC9 인벤토리는 iDRAC10과 같은 경로를 조회하므로
  [라이브 부팅](hardware-survey.md)으로 결과를 확인하세요.
- iDRAC9는 장비가 제공하는 가상 미디어 경로를 우선 사용하며, iDRAC10과 달리
  가상 미디어 암호화 설정을 변경하지 않습니다. 일회성 부팅은 SCP Import로
  설정합니다. 작업을 추적할 수 있으면 완료 후 전원을 켜며, 작업이 실패하거나
  제한 시간을 초과하면 중단합니다. 추적할 수 없는 경우의 처리 방법은
  [문제 해결](troubleshooting.md)을 참고하세요.
- 부팅 순서에서 가상 CD/DVD를 제외할 수 없으면 경고 후 일회성 부팅을
  계속합니다. 설치 후 가상 미디어를 분리하고 부팅 순서를 확인하세요.
- `redfish.powerOffWaitSeconds`는 전원 꺼짐을 확인하는 최대 대기 시간입니다.
  꺼짐이 확인되면 즉시 진행하고, 시간이 지나도 확인되지 않으면 경고 후 진행합니다.

**공통 비밀번호와 병렬 실행**

`bmc.samePassword: true`이면 전체 대상과 작업 내용을 먼저 표시하고 공통
비밀번호를 한 번만 입력받습니다. 순차 실행에도 적용되며 노드별 비밀번호
환경 변수는 무시합니다.

`bmc.parallel`이 2 이상이면 작업에 필요한 비밀번호를 먼저 받은 뒤 지정한
수만큼 동시에 처리합니다. 한 노드가 끝나면 다음 노드를 시작합니다.
예를 들어 대상이 3대이고 상한이 4대이면 3대를 동시에 처리합니다.
대상이 1대이면 항상 순차 실행합니다.

병렬 실행 중에는 화면에 전체 진행 상황만 표시하고 노드별 상세 로그는
pathset 아래 `logs/<명령>-<실행시각>-<고유값>/<hostname>.log`에 저장합니다.
일부 노드가 실패해도 나머지는 계속 처리합니다. 작업이 끝나면 실패한 노드만
다시 실행할 명령을 표시합니다.

### Butane

`butane`으로 파일을 지정하거나 `disk.raid`를 구성하면 `butane` 실행 파일이
필요합니다. 두 설정을 함께 사용할 수 있지만 같은 디스크, RAID 이름 또는
마운트 경로를 중복 지정하지 마세요.

`ignition`은 Butane 렌더링 결과에서 `storage`의 `disks`, `raid`,
`filesystems`, `files`, `directories`, `links`, `luks`와 `systemd.units`를
병합합니다. 지원하지 않는 설정(예: `passwd.users`, `kernelArguments`)에 값이
있거나 템플릿과 같은 파일 경로(예: `/etc/hostname`)를 정의하면 중단합니다.

### disk.raid (선택: 데이터 RAID)

`disk.raid`에 배열과 디스크 목록을 지정하면 `upi-forge ignition`이
RAID 구성을 Butane으로 생성해 노드별 Ignition에 병합합니다. 별도의
Butane 파일을 작성할 필요는 없습니다.

> **주의: 설치 시 지정한 데이터 디스크의 기존 데이터가 모두 삭제됩니다.**
> 대상 노드에서 Ignition이 각 디스크의 파티션 테이블을 초기화하고 디스크마다
> 파티션을 하나씩 만든 뒤 RAID 배열과 파일시스템을 생성합니다.
> OS 설치 디스크와 그 파티션, 데이터를 보존할 디스크는 제외하세요.
>
> UPI Forge는 설정에 적힌 경로를 기준으로 OS 디스크 포함 여부와 중복을
> 검사합니다. 서로 다른 경로가 같은 물리 디스크를 가리키는지는 확인할 수
> 없습니다. [라이브 부팅](hardware-survey.md)으로 각 노드의 실제 경로를 확인하세요.

```yaml
disk:
  osDisk: "/dev/disk/by-path/pci-0000:3c:00.0-nvme-1"   # OS 디스크 (아래 devices에서 제외)
  raid:
    - name: "containers"                 # md 이름(/dev/md/containers), 배열마다 고유
      level: "raid10"                    # raid0 | raid1 | raid5 | raid6 | raid10
      mount: "/var/lib/containers"       # /var·/etc 자체이거나 그 아래
      format: "xfs"                      # 선택, 기본 xfs (xfs | ext4 | btrfs)
      devices:                           # by-path 실측값, 전체 디스크, OS 디스크 제외
        - "/dev/disk/by-path/pci-0000:3d:00.0-nvme-1"
        - "/dev/disk/by-path/pci-0000:3e:00.0-nvme-1"
        - "/dev/disk/by-path/pci-0000:3f:00.0-nvme-1"
        - "/dev/disk/by-path/pci-0000:40:00.0-nvme-1"
      # mountOptions: ["defaults", "prjquota"]  # 이 예시의 XFS 기본값
      # spares: 0                        # 선택, 스페어 디스크 수
      # options: ["--chunk=512"]         # 선택, 허용된 mdadm 옵션
```

| 키 | 설명 |
|---|---|
| `name` | 배열별 고유 이름(`/dev/md/<name>`). 파티션 라벨의 접두사로도 사용합니다. 영문자, 숫자, `._-`를 사용해 30자 이내로 지정하세요. |
| `level` | `raid0`, `raid1`, `raid5`, `raid6`, `raid10` 중 하나 |
| `mount` | `/var`, `/etc` 또는 그 하위 경로. 배열마다 다른 경로를 지정하세요. |
| `format` | 파일시스템 종류: `xfs`(기본값), `ext4`, `btrfs` |
| `devices` | 배열에 사용할 전체 디스크 경로 목록. 스페어 디스크도 포함합니다. |
| `spares` | 스페어 디스크 수(기본값 `0`). `raid0`에서는 `0`만 허용합니다. |
| `mountOptions` | 마운트 옵션 목록(선택). 생략 시 파일시스템과 마운트 경로에 따라 기본값이 달라집니다. |
| `options` | `mdadm`에 전달할 추가 옵션 목록(선택) |

**디스크 수와 경로**

활성 디스크 수는 전체 디스크 수에서 스페어 수를 뺀 값입니다.
`raid0`과 `raid1`은 최소 2개, `raid5`는 3개, `raid6`는 4개가 필요합니다.
`raid10`은 최소 4개이며 활성 디스크 수가 짝수여야 합니다.

`devices`에는 `/dev/`로 시작하는 전체 디스크 경로만 지정하세요.
`-partN`, `sdaN`, `nvme…pN`, `mmcblk…pN` 등의 파티션이나
`/dev/disk/by-partlabel/`, `/dev/disk/by-partuuid/` 경로는 사용할 수 없습니다.
같은 디스크를 한 배열에 여러 번 넣거나 여러 배열에 중복 지정하지 마세요.
`devices`와 `mount`에는 `./`, `../`, `//`가 없는 정규화된 경로를 사용하세요.

**마운트 옵션(`mountOptions`)**

- `xfs`: 옵션 목록을 비우면 `/var`, `/var/lib`, `/var/lib/containers`에
  마운트할 때만 `["defaults", "prjquota"]`를 적용합니다.
- `ext4`: 기본 옵션을 추가하지 않습니다. 프로젝트 쿼터가 필요하면 해당 기능을
  활성화하고 `mountOptions`에 `prjquota`를 직접 지정하세요.
- `btrfs`: `prjquota`를 지원하지 않으므로 지정하지 마세요.

**추가 옵션(`options`)**

각 옵션은 목록의 한 항목으로 작성하세요. 값이 필요하면 `--chunk=512`처럼
등호로 연결합니다. 빈 값, 공백, 경로 구분자(`/`)는 사용할 수 없습니다.

| 값 지정 방식 | 허용하는 옵션 |
|---|---|
| 필수 | `--chunk`, `--metadata`, `--layout`, `--bitmap`, `--bitmap-chunk`, `--name`, `--consistency-policy` |
| 불가 | `--assume-clean` |
| 선택 | `--write-behind` |

단축형, 묶음형, 축약형, 위치 인자는 허용하지 않습니다. `--level`,
`--raid-devices`, `--spare-devices`와 그 별칭 대신 `level`, `devices`,
`spares`를 사용하세요.

## CSV 파일

세 CSV 파일 모두 UTF-8 BOM과 CRLF를 허용합니다. 헤더는 선택 사항이지만
사용한다면 아래 이름과 순서를 지켜야 합니다. 열 수가 맞지 않거나 중복 항목
또는 필수 값 누락이 있으면 오류가 발생합니다.

### nodes.csv — `hostname,ip`

```csv
hostname,ip
worker4.mycluster.example.com,192.0.2.111
worker5.mycluster.example.com,192.0.2.112
```

- `hostname`: FQDN 또는 짧은 이름을 사용합니다. FQDN은 `cluster.domain`에
  속해야 합니다. 짧은 이름에는 DNS 조회 시에만 도메인을 붙입니다.
  `/etc/hostname`에는 입력한 이름이 그대로 기록됩니다.
- `ip`: 노드에 고정 할당할 IPv4 주소입니다.

### nics.csv — 한 줄에 NIC 이름 하나

```csv
nic
eno1np0
eno2np1
```

라이브 부팅으로 확인한 NIC 이름을 나열하세요. `generate` 모드에서는
`activeNIC` 또는 `bond.primary`와 `bond.standby`가 이 목록에 있어야 합니다.
목록에서 사용하지 않는 NIC는 NMState에서 비활성화(`down`)됩니다.

### idracs.csv — `hostname,idrac_ip,idrac_id` (베어메탈만)

```csv
hostname,idrac_ip,idrac_id
worker4.mycluster.example.com,203.0.113.111,root
worker5.mycluster.example.com,203.0.113.112,root
```

- hostname은 nodes.csv와 **일대일 대응**해야 합니다(다른 장비 부팅 방지).
- **비밀번호는 기록하지 않습니다.** 실행 시 입력받거나 환경 변수를 씁니다.
- `iso`는 이 파일이 있으면 베어메탈용 안내를, 없으면 VM용 안내를 표시합니다.

## 환경 변수

| 변수 | 용도 |
|---|---|
| `UPI_FORGE_CONFIG` | `--config` 대신 쓸 설정 파일 경로 |
| `UPI_FORGE_IDRAC_PASSWORD` | 모든 iDRAC 공통 비밀번호 |
| `UPI_FORGE_IDRAC_PASSWORD_<HOSTNAME>` | 노드별 비밀번호. `bmc.samePassword: false`일 때 공통 비밀번호보다 우선합니다. 노드 이름의 `.`과 `-`를 `_`로 바꾸고 대문자로 표기하세요. |
