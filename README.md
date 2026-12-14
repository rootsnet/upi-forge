# UPI Forge

**한국어** | [English](README.en.md)

UPI Forge는 OpenShift 클러스터에 UPI(User-Provisioned Infrastructure) 방식으로
worker 노드를 추가하는 작업을 자동화합니다. 하나의 실행 파일로 RHCOS 이미지
준비, 노드별 Ignition·NMState 및 설치 ISO 생성, iDRAC 가상 미디어 부팅을
처리합니다.

```text
prepare → ignition → iso → 베어메탈: ISO 게시 후 boot
                         → VM: 가상 CD/DVD로 ISO 마운트 후 부팅
```

- **폐쇄망(disconnected) 지원**: 외부 Go 모듈이 없어 인터넷에 연결되지 않은
  bastion에서도 빌드할 수 있습니다. 실행 시 사용하는 외부 명령은 `oc`,
  `butane`, `coreos-installer`입니다.
- **설치 전 검증**: 노드의 도메인과 DNS 등록 상태를 확인합니다. 설치 ISO를
  만들기 전에 기존 Ignition이 대상 노드와 클러스터에 맞는지 검사합니다.
- **VM과 베어메탈 지원**: VM에서는 ISO를 직접 마운트하고, 베어메탈에서는
  iDRAC9 또는 iDRAC10의 Redfish Virtual Media를 통해 부팅합니다.

> 이 저장소의 예시 도메인(`mycluster.example.com`)과 IP(`192.0.2.x`,
> `203.0.113.x` — 문서용 예약 대역)는 모두 자리표시자입니다. 환경에 맞게
> 바꿔 사용하세요.

## 요구 사항

| 항목 | 설명 |
|---|---|
| Go | 1.23 이상 (빌드 시에만 필요) |
| `oc` | 릴리스 이미지 조회·추출 및 클러스터 사전 점검 |
| `butane` | `pathset.yaml`에서 `butane`으로 파일을 지정하거나 `disk.raid`를 구성한 경우 필요 |
| `coreos-installer` | `upi-forge prepare`가 릴리스 이미지에서 추출 |
| 웹 서버 | 베어메탈에서는 iDRAC에 ISO를 제공하고, rootfs 분리 모드에서는 VM을 포함한 대상 노드에 rootfs 이미지를 제공 |
| iDRAC | 베어메탈에서 `bmc.type`으로 `idrac10`(기본값) 또는 `idrac9` 선택 |

iDRAC10은 PowerEdge R670에서 검증했습니다. iDRAC9 드라이버는 현장에서 사용한
Redfish 스크립트를 기반으로 구현했으며, Go 드라이버 자체는 아직 실제 장비에서
검증하지 않았습니다. iDRAC8 이하는 동작을 보장하지 않습니다.

`jq`, `openssl`, `curl`, `python3` 등은 필요하지 않습니다.
실행 환경은 Linux를 기준으로 합니다(Windows/macOS는 빌드·개발만 지원).

## 설치

[Releases](../../releases)에서 미리 빌드된 linux-amd64 실행 파일을 받을 수
있습니다. tar.gz 안에 실행 파일과 예시 `configs/`, 이 README가 들어
있습니다(`SHA256SUMS`로 무결성 확인). 직접 빌드하려면 아래를 따르세요.

## 빌드

```bash
make
```

검사와 테스트를 거쳐 `bin/upi-forge`가 만들어집니다.

필요할 때만 쓰는 타깃: `make build`(검사 생략, 빌드만),
`make dist`(실행 파일 + configs 배포용 tar.gz), `make help`(전체 목록).

폐쇄망에서는 소스 코드를 복사한 뒤 `go build ./cmd/upi-forge`로 빌드할 수
있습니다. 별도의 모듈 다운로드는 필요하지 않습니다.

## 빠른 시작

예시 `configs/`를 `/opt/upi-forge/configs/`로 복사하고 도메인, IP, 작업할
하드웨어 그룹(`pathsets.active`)을 설정하세요. 기본 예시는 VM용입니다.
아래 명령은 `upi-forge`가 `PATH`에 있다고 가정합니다.

```bash
export UPI_FORGE_CONFIG=/opt/upi-forge/configs/upi-forge.yaml
upi-forge config                # 외부 접속 없이 설정 확인
mkdir -p /opt/upi-work
cd /opt/upi-work
upi-forge prepare
```

새 하드웨어 그룹은 먼저 [NIC 이름과 디스크 경로를 확인](docs/hardware-survey.md)하세요.
VM에서는 공용 ISO를 직접 마운트합니다. **베어메탈에서만** 아래 명령을 실행합니다.
게시 경로는 웹 서버 설정에 맞게 바꾸세요.

> **주의:** `live-boot`와 `boot`는 켜져 있는 대상 서버의 전원을 강제로 끕니다.
> 노드를 지정하지 않으면 선택한 그룹 전체가 대상입니다. 실행 대상과 서비스 중단
> 가능 여부를 확인한 뒤 아래 예시처럼 한 대에서 먼저 실행하세요.

```bash
upi-forge inventory
install -m 0644 coreos-x86_64.iso /var/www/html/iso/
upi-forge live-boot worker4.mycluster.example.com
```

확인한 값을 `pathset.yaml`과 `nics.csv`에 반영한 뒤 노드별 설치 파일을 만듭니다.

> **데이터 삭제 주의:** 설치 시 `disk.raid`에 지정한 디스크는 초기화됩니다.
> 제공된 베어메탈 예시의 Butane 파일도 데이터 디스크를 초기화합니다.
> OS 디스크와 보존할 데이터가 있는 디스크가 포함되지 않았는지 확인하세요.

```bash
upi-forge ignition
upi-forge iso
```

- **rootfs 분리 모드**: VM과 베어메탈 모두 부팅 전에 `coreos-x86_64-rootfs.img`를
  `iso`가 안내한 URL에서 내려받을 수 있도록 게시하세요.
- **VM**: 노드별 ISO를 가상 CD/DVD로 마운트해 부팅하고 설치 후 분리하세요.
- **베어메탈**: `iso`가 안내한 노드별 ISO를 게시한 뒤 `upi-forge boot`를
  실행하세요. 설치가 끝나면 `upi-forge eject`로 가상 미디어를 분리하세요.

환경 변수 대신 명령 앞에 `--config <경로>`를 지정해도 됩니다.

## 문서

| 문서 | 내용 |
|---|---|
| [docs/getting-started.md](docs/getting-started.md) | 처음부터 끝까지 전체 워크플로 |
| [docs/configuration.md](docs/configuration.md) | 설정 파일과 CSV 레퍼런스 |
| [docs/hardware-survey.md](docs/hardware-survey.md) | 설치 전 하드웨어 조사 (inventory / live-boot) |
| [docs/validation.md](docs/validation.md) | 사전 검증의 동작과 건너뛰기 옵션 |
| [docs/troubleshooting.md](docs/troubleshooting.md) | 자주 만나는 오류와 대처 |

## 명령 요약

| 명령 | 역할 |
|---|---|
| `upi-forge config` | 읽어 들인 설정과 계산된 경로 점검 |
| `upi-forge prepare` | RHCOS ISO/coreos-installer 준비, minimal ISO·rootfs 분리 |
| `upi-forge ignition` | 노드별 NMState YAML과 Ignition 생성 |
| `upi-forge iso [--full\|--rootfs] [NODE ...]` | 노드별 설치 ISO 생성 |
| `upi-forge boot [--from HOST] [NODE ...]` | iDRAC Virtual Media로 설치 부팅 |
| `upi-forge inventory [--from HOST] [NODE ...]` | iDRAC NIC/스토리지 인벤토리 수집 |
| `upi-forge live-boot [--from HOST] [NODE ...]` | 공용 ISO로 라이브 부팅(하드웨어 실측용) |
| `upi-forge eject [--from HOST] [NODE ...]` | 가상 미디어 분리 및 정리 (`--address IP [--bmc-type idrac9]`로 한 대만 직접 지정 가능) |
| `upi-forge version` | 빌드 버전 확인 |

상세 도움말은 `upi-forge <명령> -h`로 확인하세요.
BMC 명령(`boot`, `live-boot`, `eject`, `inventory`)은 `NODE`로 특정 노드를
선택할 수 있습니다. `--from HOST`와 `NODE ...`는 함께 사용할 수 없습니다.
공통 비밀번호와 병렬 실행은 [BMC 설정](docs/configuration.md#bmc)을 참고하세요.

외부 명령과 인자, Redfish 요청 메서드와 URL은 `upi-forge --debug boot`처럼
전역 옵션 `--debug`를 지정하면 확인할 수 있습니다.
[상세 로그 확인](docs/troubleshooting.md#상세-로그-확인)을 참고하세요.

## 안전 규칙

- 기존 Ignition과 노드별 ISO는 덮어쓰지 않습니다. NMState YAML만 내용이
  같을 때 재사용합니다.
- 노드 이름이 FQDN이면 `cluster.domain`에 속하는지 확인합니다.
- 베어메탈에서는 `nodes.csv`와 `idracs.csv`의 노드 이름이 일대일로
  대응하는지 검사합니다.
- `iso`는 Ignition의 노드 이름과 MCS 주소를 확인하고, 기본적으로 MCS 인증서를
  현재 클러스터의 인증서와 대조합니다.
- 설치 후 ISO로 다시 부팅되지 않도록 부팅 순서에서 가상 CD/DVD 제외를 시도합니다.
  변경할 수 없으면 경고 후 일회성 부팅을 계속합니다. 설치 후 가상 미디어를 분리하세요.
- iDRAC 비밀번호는 설정 파일에 저장하지 않습니다. 실행할 때 입력하거나
  환경 변수 `UPI_FORGE_IDRAC_PASSWORD`로 전달하세요.

자세한 동작은 [docs/validation.md](docs/validation.md)를 보세요.

## 라이선스

Apache License 2.0 — [LICENSE](LICENSE) 참고.
