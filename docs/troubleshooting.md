# 문제 해결

**한국어** | [English](troubleshooting.en.md)

화면이나 로그에 표시된 오류 문구로 해당 항목을 찾으세요. 도메인, DNS,
기존 Ignition 파일의 검증 기준은 [사전 검증](validation.md)을 참고하세요.

## 설정·시작 단계

**`cluster.domain이 비어 있습니다` / `알 수 없는 설정 키입니다`**

필수 값과 오류에 표시된 줄의 키 이름을 확인하세요. 수정한 뒤
`upi-forge config`로 설정을 다시 읽어 보세요.

**`pathset 이름이 디렉터리와 다릅니다`**

선택한 디렉터리 이름과 `pathset.yaml`의 `name`이 일치하는지 확인하세요.

**`workspace.tmpDir가 작업 디렉터리 밖을 가리킵니다`**

`prepare`는 임시 디렉터리 전체를 삭제합니다. `tmpDir`에는 작업 디렉터리 안의
전용 하위 경로를 지정하세요. 외부로 연결되는 심볼릭 링크도 사용할 수 없습니다.

## prepare

**`필수 명령을 찾을 수 없습니다`**

`oc`가 `PATH`에 있는지, `tools.oc`에 올바른 경로를 지정했는지 확인하세요.

**`설정의 대상 클러스터와 현재 oc 로그인 대상이 다릅니다`**

`oc whoami --show-server` 결과와 `cluster.apiURL`을 비교하세요. `prepare`는
`cluster.version`을 지정한 경우에만 클러스터 미러 설정 없이 계속할 수 있습니다.
`ignition`을 실행하기 전에는 대상 클러스터에 로그인하세요.

**릴리스 이미지 추출 실패**

`registry.pullSecret` 경로와 미러에 게시한 이미지 버전을 확인하세요.
폐쇄망(disconnected)에서는 `upi-forge --debug prepare`로 실제 조회 주소와
[미러 설정](configuration.md#릴리스-이미지와-미러-선택)을 대조하세요.

## ignition

**`MCS에 연결할 수 없습니다`**

bastion에서 `api-int` DNS 레코드와 MCS 포트(기본값 22623/tcp)에 대한
방화벽 설정을 확인하세요.

**`Butane 렌더에 실패했습니다`**

`butane` 실행 파일의 경로와 버전을 확인하세요. 직접 지정한 파일은
`butane --strict <파일>`로 검사합니다. `disk.raid`만 설정한 경우에도
`butane`이 필요합니다. 이때는 생성된 임시 파일이 아니라
[RAID 설정](configuration.md#diskraid-선택-데이터-raid)을 확인하세요.

**`storage.files에 중복 path가 있습니다`**

Butane 파일과 템플릿에서 같은 경로(예: `/etc/hostname`)를 정의했는지
확인하고 중복 항목을 제거하세요.

**`출력 파일이 이미 있습니다` / `기존 NMState YAML의 내용이 달라 덮어쓰지 않습니다`**

`ignition`은 그룹 전체를 처리합니다. 다시 만들 파일은 작업 디렉터리 밖에
백업하세요. 일부 노드만 다시 생성하려면 해당 노드로 별도 그룹을 구성하세요.
내용이 같은 NMState YAML은 그대로 재사용할 수 있습니다.

## iso

**`full ISO가 없습니다` / `rootfs ISO가 없습니다`**

작업 디렉터리와 ISO 모드를 확인하세요. `prepare --skip-rootfs-split`으로
full ISO만 준비했다면 `iso --full`을 사용하거나 `prepare`로 분리 이미지를 준비하세요.

**`rootfs 분리 모드에 필요한 rootfs URL이 비어 있습니다`**

VM도 rootfs 분리 모드에서는 웹 서버가 필요합니다. `webServer` 설정을 확인하세요.

**`기존 Ignition의 hostname이 대상 노드와 다릅니다`**

[산출물 출처 검증](validation.md)을 참고하세요. 대상 노드와 클러스터를
확인한 뒤 기존 파일을 별도로 보관하고 `ignition`부터 다시 실행하세요.

## inventory

**`BMC가 광고한 포트 리소스가 없습니다(HTTP 404)`**

일부 NIC는 장치 기능에 표시된 포트 리소스를 제공하지 않습니다. 이 경우
수집을 계속하며 `EthernetInterfaces`에 해당 포트가 있으면 링크 상태와
속도를 보충합니다. 일부 값은 비어 있을 수 있으므로 `live-boot`로 확인하세요.
포트 조회 중 404 이외의 오류가 발생하면 수집을 중단합니다.

## boot / live-boot / eject

**`ISO 파일에 접근할 수 없습니다`**

실행 호스트와 iDRAC 양쪽에서 웹 서버에 접근할 수 있는지 확인하세요.
실행 호스트의 사전 검사만 실패한다면 [ISO URL 접근 확인](validation.md)을
참고하세요.

**`Redfish 세션 생성 실패` (HTTP 401/403)**

iDRAC 계정, 비밀번호, 계정 잠금 및 Login 권한을 확인하세요. 노드별 환경 변수는
노드 이름의 `.`과 `-`를 `_`로 바꾸고 대문자로 표기합니다.
`bmc.samePassword: true`이면 노드별 변수를 무시합니다.

**`HTTP 429` (세션 수 제한)**

iDRAC의 활성 세션 수를 확인하세요. iDRAC 웹 UI에서 미사용 세션을
정리하세요. UPI Forge는 정상 종료, 오류 발생, Ctrl+C 중단 시 자기 세션
삭제를 시도하고, 삭제가 확인되지 않으면 경고합니다. 이 경고가 나오거나
세션 수가 줄지 않으면 BMC의 활성 세션을 직접 확인하세요. 다른 도구가
남긴 세션은 UPI Forge에서 확인할 수 없습니다.

**`Virtual Media 장치 목록을 조회하지 못했습니다` (HTTP 404, iDRAC9)**

`eject --address`에는 `--bmc-type idrac9`를 지정하고, CSV를 사용할 때는
`pathset.yaml`의 `bmc.type`을 확인하세요. iDRAC9는 장비가 제공한 경로,
`Systems` 경로, `Managers` 경로 순으로 조회합니다. 404일 때만 다음 경로를
시도하고 그 밖의 오류가 발생하면 중단합니다.

**SCP Import 실패 또는 시간 초과(iDRAC9)**

로그에서 `원타임 Virtual CD/DVD 부트 설정(SCP Import)이 실패했습니다` 또는
`SCP Import 작업이`로 시작하는 메시지를 확인하세요. 작업을 추적할 수 있으면
상태가 `Completed`이고, 진행률을 제공하는 경우 `PercentComplete`가 100이 된
뒤에만 전원을 켭니다. 작업 실패 또는 5분 초과 시 전원 켜기를 요청하지 않습니다.

iDRAC Job Queue에서 해당 작업과 서버 전원 상태를 확인한 뒤 문제가 발생한
노드만 다시 실행하세요. HTTP 401/403이면 계정의 SCP Import 권한을 확인하세요.

**`부트 설정을 확인하지 못했습니다` (iDRAC9)**

작업 위치가 없거나 등록 유예 시간 동안 작업이 계속 404를 반환하면
`DellAttributes`에서 일회성 부팅 설정을 확인합니다. 인증 오류나 지속적인
서버 오류, 조회 시간 초과로 중단되면 권한과 응답 상태를 확인하세요.
응답이 느리면 `redfish.attributeWaitSeconds`를 조정하세요.

확인 경로가 없거나(HTTP 404) 조회한 값이 제한 시간 안에 바뀌지 않으면
경고 후 계속합니다. iDRAC Virtual Console에서 실제 ISO 부팅 여부를 확인하세요.

**부팅 순서 변경 경고**

`부트 순서 Settings 리소스가 없어` 등의 경고는 가상 CD/DVD를 일반 부팅
순서에서 제외하지 못했다는 뜻입니다. 도구는 일회성 부팅을 계속 시도합니다.
설치 후 `upi-forge eject`로 가상 미디어를 분리하고 BIOS 부팅 순서를 확인하세요.

**순차 실행 중 실패**

그룹 전체를 처리하던 중이라면 실패한 노드부터 재개합니다. 예를 들어
`upi-forge boot --from worker5.mycluster.example.com`을 실행합니다.
노드를 직접 지정했다면 남은 노드만 나열한 재시도 명령을 사용하세요.

**병렬 실행 중 일부 노드 실패**

다른 노드의 작업은 계속됩니다. pathset 아래
`logs/<명령>-<실행시각>-<고유값>/<hostname>.log`에서 원인을 확인하세요.
실패한 노드가 연속적이지 않을 수 있으므로 `--from` 대신 실행 종료 시
표시된 명령으로 해당 노드만 재시도하세요.

**설치 후 다시 설치 화면으로 부팅하는 경우**

가상 미디어가 연결되어 있는지 확인하세요. 베어메탈은 `upi-forge eject`로,
VM은 하이퍼바이저에서 가상 CD/DVD를 분리하세요.

## 설치 후

**노드가 클러스터에 나타나지 않는 경우**

`oc get csr`로 승인 대기 중인 인증서 서명 요청을 확인하세요.
대상 노드의 요청인지 확인한 뒤 `oc adm certificate approve <csr-name>`으로 승인하세요.

## 상세 로그 확인

전역 옵션 `--debug`를 명령 앞에 지정하거나 `logger.debug: true`를 설정하세요.
아래는 `upi-forge --debug prepare`의 출력 예시입니다.

```text
debug: 실행: oc whoami
debug: 실행: oc whoami --show-server
```

외부 명령과 인자, Redfish 요청 메서드와 URL, 세션 생성·삭제 결과를 확인할 수
있습니다. Butane이 표준 오류로 보낸 메시지도 표시됩니다. 병렬 실행에서는
노드별 로그 파일에 기록됩니다.

UPI Forge는 Redfish 요청 본문, 세션 토큰, 비밀번호를 디버그 로그에 출력하지
않습니다. 로그를 공유하기 전에는 호스트 이름과 내부 주소 등 환경 정보를 확인하세요.
