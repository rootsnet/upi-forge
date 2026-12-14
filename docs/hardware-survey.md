# 설치 전 하드웨어 조사

**한국어** | [English](hardware-survey.en.md)

새 하드웨어 그룹의 구성을 확정하기 전에 **운영체제가 인식하는 NIC 이름과
디스크 경로**를 확인하세요. 펌웨어 화면이나 장비 문서의 표기와 다를 수
있습니다.

`prepare`로 만든 공용 ISO(`coreos-x86_64.iso`)로 부팅해 확인합니다.
노드별 Ignition과 설치 ISO는 필요하지 않습니다. 아직 확인하지 않은
`disk.osDisk`와 NIC 이름에는 설정 형식에 맞는 임시 값을 사용할 수 있습니다.

## 베어메탈 (iDRAC9 / iDRAC10)

pathset의 `bmc.type`으로 장비 세대를 지정합니다(생략 시 `idrac10`).
iDRAC9의 인벤토리는 iDRAC10과 같은 조회 경로를 사용하므로 결과는
`live-boot` 실측으로 확정하기 전까지 참고용입니다.

### 1. inventory — iDRAC 참고 정보 수집

```bash
upi-forge inventory
```

iDRAC이 보고하는 NIC 정보(MAC 주소, 링크 상태, 속도)와 스토리지 정보
(컨트롤러, PCI 주소)를 조회해 저장합니다. 서버 전원이나 설정을 변경하지
않습니다.

출력: `<pathset>/inventory/<hostname>/nic-inventory.{yaml,json}`,
`storage-inventory.{yaml,json}`

두 문서 모두 스키마 버전을 포함합니다(`schema_version` / `SchemaVersion`).
스토리지 인벤토리의 키는 장비 중립 이름을 사용합니다(`BmcAddress`,
`SlotType`, `ControllerId`).

일부 장비에서는 iDRAC이 제공한 포트 경로에 해당 리소스가 없어 HTTP 404
경고가 나타납니다. 수집은 계속되며, 가능한 경우 `EthernetInterfaces`에서
링크 상태와 속도를 보충합니다. 일부 값은 비어 있을 수 있습니다.
[인벤토리 경고](troubleshooting.md#inventory)를 참고하세요.

주의: 스토리지의 by-path 값은 PCI 주소까지만 확정된 **예상값**입니다.
접미사(`-nvme-1` 등)는 커널이 붙이므로 반드시 라이브 부팅으로 확인하세요.

### 2. live-boot — 기본 이미지로 부팅해 실측

> **주의:** `live-boot`는 실행 중인 대상 서버의 전원을 강제로 끕니다.
> 노드를 지정하지 않으면 그룹 전체가 대상입니다. 서비스 중단이 가능한지
> 확인한 뒤 먼저 한 대에서 실행하세요.

공용 ISO를 웹 서버에 게시합니다. 아래 예시의 게시 경로와 노드 이름은
환경에 맞게 변경하세요.

```bash
install -m 0644 coreos-x86_64.iso /var/www/html/iso/
upi-forge live-boot worker4.mycluster.example.com
```

다른 그룹을 선택하려면 `upi-forge --pathset <이름> live-boot <노드>`를 사용하세요.
iDRAC Virtual Console에서 다음 명령을 실행합니다. 긴급 모드(emergency mode)에서도
확인할 수 있습니다.

```bash
ip -br link                 # NIC 이름과 링크 상태
ls -l /sys/class/net/       # NIC ↔ PCI 주소 대응
ls -l /dev/disk/by-path/    # OS 설치 디스크와 RAID·Butane 대상 디스크 경로
```

inventory의 MAC 주소와 대조하면 어떤 이름이 어떤 물리 포트인지 확정할 수
있습니다.

### 3. 설정 반영

확인한 값을 `pathset.yaml`의 `disk.osDisk`, `network.activeNIC` 또는
`network.bond`와 `nics.csv`에 반영하세요. RAID를 구성하면 각 노드에서
`disk.raid` 또는 Butane에 지정할 디스크가 OS 디스크와 다른지 확인하세요.
구성이 다른 노드는 별도 그룹으로 분리한 뒤 `ignition`을 실행하세요.

## VM

`live-boot`는 iDRAC 전용이므로 VM에는 해당되지 않습니다. 하이퍼바이저에서
기본 이미지를 가상 CD/DVD로 마운트해 부팅한 뒤, 위와 같은 명령으로
확인합니다. VM은 같은 템플릿에서 복제하면 구성이 동일하므로 한 대만
확인해도 충분한 경우가 많습니다.

## 전체 순서 요약

```text
prepare → 베어메탈: inventory → 공용 ISO 게시 → live-boot
        → VM: 공용 ISO를 직접 마운트해 부팅

하드웨어 확인 → pathset.yaml과 nics.csv 갱신 → ignition → iso → 설치 부팅
```
