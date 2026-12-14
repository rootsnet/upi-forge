# 설치 절차

**한국어** | [English](getting-started.en.md)

UPI Forge로 OpenShift 클러스터에 worker 노드를 추가하는 절차입니다.
예시의 도메인과 IP 주소는 환경에 맞게 변경하세요.

- 클러스터 도메인: `mycluster.example.com`
- 노드망: `192.0.2.0/24` (게이트웨이 `.1`, DNS `.10`/`.11`)
- iDRAC 관리망: `203.0.113.0/24`
- ISO 게시 웹 서버: `http://192.0.2.50:8080/iso`

## 0. 사전 준비

- bastion에서 대상 클러스터에 `oc` 로그인이 되어 있어야 합니다
  (`oc whoami --show-server`가 `https://api.mycluster.example.com:6443`).
- 추가할 노드의 **DNS 정방향(A) 레코드**를 미리 등록합니다.
  역방향(PTR)은 선택이지만, 등록한다면 정방향과 일치해야 합니다.
- 릴리스 이미지를 가져올 때 사용할 pull secret 파일을 준비합니다.
- `butane` 파일을 지정하거나 `disk.raid`를 구성하는 경우 bastion에
  `butane` 실행 파일을 준비합니다.

## 1. 설정 작성

`configs/`를 원하는 위치(예: `/opt/upi-forge/configs/`)로 복사한 뒤:

1. `upi-forge.yaml` — 클러스터 도메인, 레지스트리, 웹 서버 주소를 채웁니다.
2. `pathsets/<이름>/` — 하드웨어 그룹(pathset)마다 디렉터리를 만듭니다.
   같은 pathset의 노드는 **디스크 by-path와 NIC 구성이 동일**해야 합니다.
   - `pathset.yaml` — OS 디스크, 데이터 RAID(선택), 네트워크, Butane 파일 경로(선택)
   - `nodes.csv` — `hostname,ip`
   - `nics.csv` — 사용할 NIC 이름 목록
   - `idracs.csv` — (베어메탈만) `hostname,idrac_ip,idrac_id`
3. `upi-forge.yaml`의 `pathsets.active`로 작업할 그룹을 선택합니다.
   한 번만 바꾸려면 전역 옵션 `--pathset <이름>`을 씁니다.

필드 상세는 [configuration.md](configuration.md)를 보세요.

```bash
upi-forge --config /opt/upi-forge/configs/upi-forge.yaml config
```

어떤 클러스터·pathset·경로가 사용되는지 외부 접속 없이 확인합니다.
이후 예시는 `UPI_FORGE_CONFIG` 환경 변수를 설정했다고 가정합니다.

```bash
export UPI_FORGE_CONFIG=/opt/upi-forge/configs/upi-forge.yaml
```

## 2. 이미지와 도구 준비 — `prepare`

산출물을 저장할 작업 디렉터리에서 실행합니다.

```bash
mkdir -p /opt/upi-work && cd /opt/upi-work
upi-forge prepare
```

릴리스 이미지에서 RHCOS full ISO와 `coreos-installer`를 추출하고,
minimal ISO와 rootfs 이미지를 분리합니다.

생성물: `coreos-x86_64.iso`, `coreos-installer`,
`coreos-x86_64-minimal.iso`, `coreos-x86_64-rootfs.img`

- 대상 클러스터를 확인하면 클러스터의 버전, 릴리스 이미지와 미러 설정을
  조회합니다. 버전 지정과 오프라인 준비 조건은 [사전 점검](validation.md)을 참고하세요.
- full ISO만 사용한다면 `--skip-rootfs-split`으로 분리를 생략할 수 있습니다.

## 3. 하드웨어 구성 확인

새 하드웨어 그룹은 운영체제가 인식한 NIC 이름과 디스크 경로를 확인한 뒤
`pathset.yaml`과 `nics.csv`에 반영하세요.

- **베어메탈**: `inventory`로 장비 정보를 조회하고, 공용 ISO를 게시한 뒤
  `live-boot`로 부팅합니다. **실행 중인 서버의 전원이 강제로 꺼지므로**
  [하드웨어 조사 절차](hardware-survey.md)에 따라 대상을 먼저 확인하세요.
- **VM**: 하이퍼바이저에서 공용 ISO(`coreos-x86_64.iso`)를 직접 마운트해
  부팅합니다.

## 4. 노드별 Ignition/NMState 생성 — `ignition`

> **데이터 삭제 주의:** 설치 시 Ignition이 `disk.raid`에 지정된 데이터
> 디스크를 초기화합니다. 베어메탈 예시의 기본 Butane 파일에도 초기화 설정이
> 있습니다. 각 노드에서 OS 디스크와 보존할 디스크가 제외되었는지 확인하세요.
> [데이터 RAID 설정](configuration.md#diskraid-선택-데이터-raid)을 참고하세요.

```bash
upi-forge ignition
```

선택한 그룹의 `nodes.csv`에 있는 모든 노드에 대해 `<hostname>.yaml`(NMState)과
`<hostname>.ign`(Ignition)을 만듭니다. 생성 전에 다음 항목을 확인합니다.

- FQDN으로 입력한 노드 이름이 클러스터 도메인에 속하는지
- DNS 정방향 등록 및 역방향 조회 결과의 일치 여부([검증 조건](validation.md))
- `oc` 로그인 대상과 설정의 클러스터 일치

Machine Config Server(MCS)의 인증서 체인은 실행 시 클러스터에서 읽어
Ignition에 포함하며, 별도 파일로 저장하지 않습니다. `disk.raid`를 구성하면
Butane 설정을 자동 생성합니다. 직접 지정한 `butane` 파일이 있으면 그 내용도
렌더링해 병합합니다.

기존 `<hostname>.ign`이 있으면 덮어쓰지 않고 중단합니다. 다시 만들려면
해당 파일을 백업해 작업 디렉터리 밖으로 옮긴 뒤 실행하세요.

## 5. 노드별 설치 ISO 생성 — `iso`

아래 예시 중 하나를 선택하세요. 기존 설치 ISO가 있으면 해당 파일을 덮어쓰지 않고 중단합니다.

```bash
upi-forge iso                                  # pathset의 iso.useRootfs 사용
upi-forge iso --rootfs                         # 이번 실행만 rootfs 분리 모드
upi-forge iso --full worker4.mycluster.example.com   # 특정 노드만
```

노드별 `<hostname>.iso`를 만듭니다. Ignition·NMState·설치 디스크 설정이
ISO 안에 들어가므로 부팅만 하면 자동 설치됩니다.

- **full 모드**: 별도의 rootfs 이미지 없이 설치 ISO 하나로 부팅합니다.
- **rootfs 분리 모드**: ISO는 작지만, 부팅한 노드가 웹 서버에서
  `coreos-x86_64-rootfs.img`를 내려받아야 합니다(VM 대상이어도 웹 서버 필요).

`iso`는 먼저 기존 `<hostname>.ign`의 대상 노드, 클러스터 주소, 인증서를
검증합니다. 자세한 내용은 [사전 검증](validation.md)을 참고하세요.

## 6. 게시와 부팅

rootfs 분리 모드에서는 **VM과 베어메탈 모두** 부팅 전에 rootfs 이미지를
게시하세요. 아래 예시는 웹 서버의 게시 디렉터리가 `/var/www/html/iso/`인 경우입니다.

```bash
# rootfs 분리 모드에서만 실행
install -m 0644 coreos-x86_64-rootfs.img /var/www/html/iso/
```

### 베어메탈 (iDRAC9 / iDRAC10)

`bmc.type`을 장비에 맞게 설정하세요(기본값 `idrac10`). `iso`가 안내한
노드별 ISO를 게시합니다. 아래는 공개 예시의 두 노드를 설치하는 경우입니다.

> **주의:** `boot`는 대상 서버의 전원을 강제로 끈 뒤 설치 ISO로 부팅합니다.
> 노드를 지정하지 않으면 그룹 전체가 대상입니다. 서비스 중단이 가능한지
> 확인하고 설치 대상과 ISO를 대조하세요.

```bash
install -m 0644 worker4.mycluster.example.com.iso worker5.mycluster.example.com.iso /var/www/html/iso/
upi-forge boot
```

기본적으로 노드별로 iDRAC 비밀번호를 입력받아 순차 처리합니다.
[공통 비밀번호와 병렬 실행](configuration.md#bmc)은 각각 `bmc.samePassword`와
`bmc.parallel`로 설정합니다.

그룹 전체를 순차 처리하다 실패하면 `--from <hostname>`으로 재개합니다.
노드를 직접 지정했다면 남은 대상만, 병렬 실행에서는 실패한 노드만
재시도하도록 안내합니다. 오류를 해결한 뒤 화면에 표시된 명령을 사용하세요.

### VM

`idracs.csv`가 없으면 `iso`는 VM용 안내를 출력합니다. 하이퍼바이저에서
해당 노드의 ISO를 가상 CD/DVD로 마운트하고 부팅하세요.

## 7. 설치 후

베어메탈에서는 `upi-forge eject`를 실행하세요. CSV 없이 iDRAC9 한 대만
지정하려면 `upi-forge eject --address 203.0.113.21 --bmc-type idrac9`를
사용하세요. VM에서는 하이퍼바이저에서 가상 CD/DVD를 분리하세요.

클러스터에서 새 노드의 인증서 서명 요청(CSR)을 확인하고 해당 요청을 승인합니다.

```bash
oc get csr
oc adm certificate approve <csr-name>
oc get nodes
```

## 자동화 팁

- iDRAC 비밀번호를 대화형으로 입력하기 어려운 환경에서는 환경 변수를
  사용합니다: 공통 `UPI_FORGE_IDRAC_PASSWORD`, 노드별
  `UPI_FORGE_IDRAC_PASSWORD_<HOSTNAME>` (hostname의 `.`과 `-`는 `_`로,
  대문자로: `worker4.mycluster.example.com` →
  `UPI_FORGE_IDRAC_PASSWORD_WORKER4_MYCLUSTER_EXAMPLE_COM`).
- 여러 클러스터를 관리한다면 클러스터별로 설정 디렉터리를 분리하고
  `UPI_FORGE_CONFIG`로 대상 설정을 선택하는 것을 권장합니다.
