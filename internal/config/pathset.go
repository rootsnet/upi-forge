package config

import (
	"fmt"
	"net"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"upi-forge/internal/yamlx"
)

// NetworkSource는 NMState YAML을 어떻게 준비할지 나타냅니다.
type NetworkSource string

const (
	// NetworkGenerate는 nodes.csv, nics.csv, pathset 설정으로 YAML을 생성합니다.
	NetworkGenerate NetworkSource = "generate"
	// NetworkCopy는 미리 준비한 <hostname>.yaml을 작업 디렉터리로 복제합니다.
	NetworkCopy NetworkSource = "copy"
)

// PathsetFileName은 pathset 디렉터리 안의 설정 파일 이름입니다.
const PathsetFileName = "pathset.yaml"

// BMCTypeIDRAC10은 기본 BMC 종류입니다. bmc.type을 생략하면 이 값입니다.
const BMCTypeIDRAC10 = "idrac10"

// BMCTypeIDRAC9는 iDRAC9 세대 장비의 BMC 종류입니다.
const BMCTypeIDRAC9 = "idrac9"

// SupportedBMCTypes는 이 바이너리가 구현한 BMC 종류 목록입니다.
// 다른 장비 지원을 추가할 때 여기와 cli의 구현 선택에 함께 항목을 추가합니다.
var SupportedBMCTypes = []string{BMCTypeIDRAC10, BMCTypeIDRAC9}

// BMC는 idracs.csv의 관리 컨트롤러에 사용할 구현을 지정합니다.
// hostname/ip 형식의 CSV는 공통이고, Redfish 리소스 경로와 부팅 절차가
// 장비 종류에 따라 달라 구현 선택이 필요합니다.
type BMC struct {
	// Type은 BMC 종류입니다. 생략하면 idrac10입니다.
	Type string
	// SamePassword가 true면 모든 노드가 같은 BMC 비밀번호를 쓴다고 보고
	// 한 번만 입력받습니다. 노드별 환경 변수는 이 경우 무시됩니다.
	SamePassword bool
	// Parallel은 BMC 명령(boot, live-boot, eject, inventory)의 동시 실행
	// 노드 수 상한입니다. 0 또는 1이면 순서대로 처리합니다.
	// 2 이상이면 노드마다 하위 프로세스를 띄워 병렬로 처리하고, 노드별
	// 출력은 pathset의 logs/ 아래 파일로 남깁니다.
	Parallel int
}

// Pathset은 디스크 by-path와 NIC 구성이 같은 하드웨어 그룹 설정입니다.
// 기존 pathset-N/env.sh에 해당합니다.
type Pathset struct {
	Name        string
	Description string
	ISO         ISOSpec
	Disk        Disk
	// Butane은 pathset 디렉터리 기준 Butane 파일 경로입니다. 비우면 병합하지 않습니다.
	Butane  string
	Network Network
	Files   Files
	BMC     BMC

	dir string // pathset 디렉터리 절대 경로
}

// ISOSpec은 ISO 생성 기본 모드입니다.
type ISOSpec struct {
	// UseRootfs가 true면 minimal ISO와 분리 rootfs를 사용합니다.
	UseRootfs bool
}

// Disk는 OS 설치 대상 디스크와 선택적 데이터 RAID 구성입니다.
type Disk struct {
	// OSDisk는 RHCOS를 설치할 디스크의 실측 /dev/disk/by-path 값입니다.
	// Butane의 wipe 또는 RAID 대상에 절대 포함하면 안 됩니다.
	OSDisk string
	// RAID는 추가(데이터) 디스크로 만들 소프트웨어 RAID(mdraid) 배열
	// 목록입니다. 비우면 RAID을 만들지 않습니다. 손으로 쓴 butane 파일과
	// 함께 쓸 수 있으며(둘 다 병합), 기존 Butane 병합 경로로 처리됩니다.
	RAID []RAIDArray
}

// RAIDArray는 데이터 디스크들을 묶는 mdraid 배열 하나의 설정입니다.
// 지정한 디바이스를 각각 단일 파티션으로 나눈 뒤 그 파티션들을 묶어
// 하나의 파일시스템으로 mount합니다. OS 디스크(disk.osDisk)는 절대
// 포함하면 안 됩니다. Butane storage.{disks,raid,filesystems}로 렌더됩니다.
type RAIDArray struct {
	// Name은 md 디바이스 이름입니다(/dev/md/<name>). 파티션 라벨의
	// 접두사로도 쓰이므로 배열마다 고유해야 합니다.
	Name string
	// Level은 mdraid 레벨입니다: raid0, raid1, raid5, raid6, raid10.
	Level string
	// Mount는 파일시스템을 mount할 절대 경로입니다.
	Mount string
	// Format은 파일시스템 종류입니다. 비우면 xfs입니다(xfs, ext4, btrfs).
	Format string
	// Devices는 배열에 넣을 전체 디스크 경로 목록입니다(/dev/... 실측값).
	// 도구가 각 디스크를 직접 파티셔닝하므로 파티션이 아니라 전체 디스크를
	// 지정해야 합니다. OS 디스크와 그 파티션은 포함할 수 없습니다.
	Devices []string
	// Spares는 스페어 디스크 수입니다(0이면 없음). 활성 디스크 수는
	// len(Devices) - Spares이며, 레벨별 최소 활성 디스크 수를 만족해야 합니다.
	Spares int
	// Options는 mdadm에 그대로 전달할 추가 플래그입니다(선택). 디바이스
	// 경로나 선언값과 충돌하는 플래그(level/raid-devices/spare-devices)는
	// 넣을 수 없습니다(Validate가 거부).
	Options []string
	// MountOptions는 mount 유닛의 마운트 옵션입니다(선택). 비우면 컨테이너
	// 저장소(/var/lib/containers)에 한해 기본값이 적용됩니다.
	MountOptions []string
}

// Network는 NMState 생성에 필요한 값입니다.
type Network struct {
	Source       NetworkSource
	SourceDir    string // source가 copy일 때 원본 YAML 디렉터리
	Gateway      string
	PrefixLength int
	DNS          []string
	Bonding      bool
	ActiveNIC    string
	Bond         Bond
}

// Bond는 active-backup bond 설정입니다.
type Bond struct {
	Name    string
	Mode    string
	Primary string
	Standby string
	MIIMon  int
}

// Files는 pathset 디렉터리 안의 CSV 파일 이름입니다.
type Files struct {
	Nodes  string
	NICs   string
	IDRACs string
}

// LoadPathset은 설정에서 선택한 pathset을 읽습니다.
func (c *Config) LoadPathset() (*Pathset, error) {
	return c.LoadPathsetNamed(c.Pathsets.Active)
}

// LoadPathsetNamed는 이름으로 pathset을 읽습니다.
// pathset 전용 명령(인벤토리, 라이브 부팅)에서 --pathset으로 다른 그룹을 지정할 때 사용합니다.
func (c *Config) LoadPathsetNamed(name string) (*Pathset, error) {
	if name == "" {
		return nil, fmt.Errorf("pathset 이름이 비어 있습니다")
	}
	if strings.ContainsRune(name, os.PathSeparator) || name == ".." {
		return nil, fmt.Errorf("pathset 이름은 디렉터리 이름 하나여야 합니다: %q", name)
	}
	dir := filepath.Join(c.PathsetsDir(), name)
	file := filepath.Join(dir, PathsetFileName)

	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("pathset 설정을 읽지 못했습니다: %s: %w", file, err)
	}
	root, err := yamlx.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("pathset 설정을 해석하지 못했습니다: %s: %w", file, err)
	}

	ps := &Pathset{dir: dir}
	if err := ps.decode(root); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if ps.Name == "" {
		ps.Name = name
	}
	if ps.Name != name {
		return nil, fmt.Errorf("%s: pathset 이름이 디렉터리와 다릅니다: 디렉터리=%s, name=%s", file, name, ps.Name)
	}
	ps.applyDefaults()
	if err := ps.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return ps, nil
}

func (p *Pathset) decode(root *yamlx.Node) error {
	m := yamlx.NewMapper(root)

	m.String("name", &p.Name)
	m.String("description", &p.Description)
	m.String("butane", &p.Butane)

	iso := m.Section("iso")
	iso.Bool("useRootfs", &p.ISO.UseRootfs)

	disk := m.Section("disk")
	disk.String("osDisk", &p.Disk.OSDisk)
	for _, rm := range disk.Seq("raid") {
		var a RAIDArray
		rm.String("name", &a.Name)
		rm.String("level", &a.Level)
		rm.String("mount", &a.Mount)
		rm.String("format", &a.Format)
		rm.Strings("devices", &a.Devices)
		rm.Int("spares", &a.Spares)
		rm.Strings("options", &a.Options)
		rm.Strings("mountOptions", &a.MountOptions)
		p.Disk.RAID = append(p.Disk.RAID, a)
	}

	network := m.Section("network")
	var source string
	network.String("source", &source)
	p.Network.Source = NetworkSource(source)
	network.String("sourceDir", &p.Network.SourceDir)
	network.String("gateway", &p.Network.Gateway)
	network.Int("prefixLength", &p.Network.PrefixLength)
	network.Strings("dns", &p.Network.DNS)
	network.Bool("bonding", &p.Network.Bonding)
	network.String("activeNIC", &p.Network.ActiveNIC)

	bond := network.Section("bond")
	bond.String("name", &p.Network.Bond.Name)
	bond.String("mode", &p.Network.Bond.Mode)
	bond.String("primary", &p.Network.Bond.Primary)
	bond.String("standby", &p.Network.Bond.Standby)
	bond.Int("miimon", &p.Network.Bond.MIIMon)

	files := m.Section("files")
	files.String("nodes", &p.Files.Nodes)
	files.String("nics", &p.Files.NICs)
	files.String("idracs", &p.Files.IDRACs)

	bmc := m.Section("bmc")
	bmc.String("type", &p.BMC.Type)
	bmc.Bool("samePassword", &p.BMC.SamePassword)
	bmc.Int("parallel", &p.BMC.Parallel)

	return m.Finish()
}

func (p *Pathset) applyDefaults() {
	if p.Network.Source == "" {
		p.Network.Source = NetworkGenerate
	}
	if p.Network.SourceDir == "" {
		p.Network.SourceDir = "network-yaml"
	}
	if p.Network.PrefixLength == 0 {
		p.Network.PrefixLength = 24
	}
	if p.Files.Nodes == "" {
		p.Files.Nodes = "nodes.csv"
	}
	if p.Files.NICs == "" {
		p.Files.NICs = "nics.csv"
	}
	if p.Files.IDRACs == "" {
		p.Files.IDRACs = "idracs.csv"
	}
	if p.BMC.Type == "" {
		p.BMC.Type = BMCTypeIDRAC10
	}
	for i := range p.Disk.RAID {
		if p.Disk.RAID[i].Format == "" {
			p.Disk.RAID[i].Format = "xfs"
		}
		// 컨테이너 저장소는 prjquota가 필요합니다(Red Hat 권장). 명시하지
		// 않으면 기존 예시와 동일한 기본값을, 검증된 XFS 구성에만 자동
		// 적용합니다. btrfs는 prjquota를 지원하지 않고(마운트 실패), ext4는
		// 프로젝트 쿼터 기능 설정이 필요하므로 자동 적용 대상에서 제외합니다.
		if len(p.Disk.RAID[i].MountOptions) == 0 &&
			p.Disk.RAID[i].Format == "xfs" && coversContainerStorage(p.Disk.RAID[i].Mount) {
			p.Disk.RAID[i].MountOptions = []string{"defaults", "prjquota"}
		}
	}
	if p.Network.Bonding {
		if p.Network.Bond.Mode == "" {
			p.Network.Bond.Mode = "active-backup"
		}
		if p.Network.Bond.MIIMon == 0 {
			p.Network.Bond.MIIMon = 100
		}
	}
	// 빈 DNS 항목은 제거합니다. 셸에서 DNS2/DNS3를 비워 두던 동작과 같습니다.
	dns := make([]string, 0, len(p.Network.DNS))
	for _, s := range p.Network.DNS {
		if s = strings.TrimSpace(s); s != "" {
			dns = append(dns, s)
		}
	}
	p.Network.DNS = dns
}

// Validate는 pathset 설정의 필수 항목과 형식을 확인합니다.
func (p *Pathset) Validate() error {
	if p.Disk.OSDisk == "" {
		return fmt.Errorf("disk.osDisk가 비어 있습니다")
	}
	if err := p.validateRAID(); err != nil {
		return err
	}
	// bmc.type 오타나 이 바이너리가 모르는 종류는 BMC 명령 실행 시점이
	// 아니라 설정 검증 시점에 잡습니다. VM 전용 pathset(idracs.csv 없음)도
	// 값을 넣었다면 유효해야 합니다.
	if !slices.Contains(SupportedBMCTypes, p.BMC.Type) {
		return fmt.Errorf("지원하지 않는 bmc.type입니다: %q (지원: %s)",
			p.BMC.Type, strings.Join(SupportedBMCTypes, ", "))
	}
	if p.BMC.Parallel < 0 {
		return fmt.Errorf("bmc.parallel은 0 이상이어야 합니다: %d", p.BMC.Parallel)
	}
	switch p.Network.Source {
	case NetworkGenerate, NetworkCopy:
	default:
		return fmt.Errorf("network.source는 generate 또는 copy만 사용할 수 있습니다: %q", p.Network.Source)
	}
	// network.dns 형식은 copy 모드에서도 항목이 있을 때 확인합니다.
	// copy pathset은 네트워크 값 검증을 건너뛰지만 ignition의 DNS 등록
	// 검증(copy에서는 선택 사항)이 이 목록을 쓰므로, 형식 오류를
	// ignition 실행 시점이 아니라 설정 검증 시점에 잡습니다.
	for _, s := range p.Network.DNS {
		if net.ParseIP(s) == nil {
			return fmt.Errorf("network.dns 항목이 유효한 IP가 아닙니다: %q", s)
		}
	}
	if p.Network.Source != NetworkGenerate {
		return nil
	}

	if p.Network.Gateway == "" {
		return fmt.Errorf("network.gateway가 비어 있습니다")
	}
	// 참고: net.ParseIP는 IPv6 주소도 통과시키며, 이는 의도된 동작입니다
	// (수작업 구성을 막지 않기로 확정된 운영 정책입니다).
	// 다만 generate 모드의 NMState 생성기는 IPv4 전용 YAML(ipv4 블록,
	// 0.0.0.0/0 경로)을 만들므로, 여기에 IPv6 값을 넣으면 그대로 ipv4
	// 필드에 들어가 노드에서 적용에 실패합니다. IPv6 구성이 필요하면
	// network.source: copy로 준비한 YAML을 사용하십시오(네트워크 값 검증도
	// 건너뜁니다).
	if net.ParseIP(p.Network.Gateway) == nil {
		return fmt.Errorf("network.gateway가 유효한 IP가 아닙니다: %q", p.Network.Gateway)
	}
	if p.Network.PrefixLength < 1 || p.Network.PrefixLength > 32 {
		return fmt.Errorf("network.prefixLength는 1~32 사이여야 합니다: %d", p.Network.PrefixLength)
	}
	if len(p.Network.DNS) == 0 {
		return fmt.Errorf("network.dns에 최소 한 개의 DNS 서버가 필요합니다")
	}
	if !p.Network.Bonding {
		if p.Network.ActiveNIC == "" {
			return fmt.Errorf("network.bonding이 false이면 network.activeNIC이 필요합니다")
		}
		return nil
	}

	b := p.Network.Bond
	if b.Name == "" || b.Primary == "" || b.Standby == "" {
		return fmt.Errorf("network.bonding이 true이면 bond.name, bond.primary, bond.standby가 필요합니다")
	}
	if b.Primary == b.Standby {
		return fmt.Errorf("bond.primary와 bond.standby는 달라야 합니다: %q", b.Primary)
	}
	if b.Name == b.Primary || b.Name == b.Standby {
		return fmt.Errorf("bond.name은 물리 NIC 이름과 달라야 합니다: %q", b.Name)
	}
	// NMState 생성기는 active-backup 전제(primary 지정)로 YAML을 만듭니다.
	// 다른 모드나 오타를 그대로 두면 생성은 성공하고 노드 부팅 후 NMState
	// 적용 단계에서 실패하므로 설정 검증 시점에 잡습니다.
	if b.Mode != "active-backup" {
		return fmt.Errorf("bond.mode는 active-backup만 지원합니다: %q", b.Mode)
	}
	if b.MIIMon < 1 {
		return fmt.Errorf("bond.miimon은 1 이상이어야 합니다: %d", b.MIIMon)
	}
	return nil
}

// RAID 레벨별 최소 활성 디스크 수입니다(spares 제외). 여기 없는 레벨은
// 지원하지 않습니다.
var raidMinActive = map[string]int{
	"raid0":  2,
	"raid1":  2,
	"raid5":  3,
	"raid6":  4,
	"raid10": 4,
}

// raidLevels는 오류 메시지에 쓸 지원 레벨 목록입니다(정렬된 표시용).
var raidLevels = []string{"raid0", "raid1", "raid5", "raid6", "raid10"}

// raidFormats는 지원하는 파일시스템 종류입니다.
var raidFormats = map[string]bool{"xfs": true, "ext4": true, "btrfs": true}

// raidNameRe는 md 이름/파티션 라벨에 안전한 문자만 허용합니다.
var raidNameRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// validateRAID는 disk.raid 배열들을 검증합니다. 레벨·디스크 수(부족/초과),
// OS 디스크 혼입, 중복(배열 내/배열 간), 형식 오류를 설정 로드 시점에
// 잡아, 잘못된 구성이 노드 부팅 시 mdadm에서야 터지는 것을 막습니다.
func (p *Pathset) validateRAID() error {
	if len(p.Disk.RAID) == 0 {
		return nil
	}
	seenName := map[string]bool{}
	seenMount := map[string]bool{}
	seenDevice := map[string]bool{} // 모든 배열에 걸쳐 같은 디스크 중복 방지
	for i, a := range p.Disk.RAID {
		where := fmt.Sprintf("disk.raid[%d]", i)

		if a.Name == "" {
			return fmt.Errorf("%s.name이 비어 있습니다", where)
		}
		if !raidNameRe.MatchString(a.Name) || len(a.Name) > 30 {
			return fmt.Errorf("%s.name은 영문/숫자/._-로 30자 이하여야 합니다: %q", where, a.Name)
		}
		if seenName[a.Name] {
			return fmt.Errorf("%s.name이 다른 배열과 중복됩니다: %q", where, a.Name)
		}
		seenName[a.Name] = true

		min, ok := raidMinActive[a.Level]
		if !ok {
			return fmt.Errorf("%s.level은 %s 중 하나여야 합니다: %q", where, strings.Join(raidLevels, ", "), a.Level)
		}

		if a.Mount == "" {
			return fmt.Errorf("%s.mount가 비어 있습니다", where)
		}
		// 비정규 경로(./ .. // 등)는 거부합니다 — 생성 Butane과 중복 검사가
		// 정규화된 경로를 쓰도록. path.Clean은 OS와 무관한 슬래시 경로 규칙을
		// 쓰므로 Windows에서도 동일하게 동작합니다.
		if path.Clean(a.Mount) != a.Mount {
			return fmt.Errorf("%s.mount는 정규화된 절대 경로여야 합니다(./ .. // 등 불가): %q", where, a.Mount)
		}
		// 생성기는 항상 with_mount_unit을 쓰며, Butane은 이때 마운트 경로를
		// /var·/etc 자체 또는 그 아래로만 허용합니다. 범위 밖 경로는 설정
		// 검증 시점에 잡아, Butane 렌더 단계에서야 실패하지 않게 합니다.
		if a.Mount != "/var" && a.Mount != "/etc" &&
			!strings.HasPrefix(a.Mount, "/var/") && !strings.HasPrefix(a.Mount, "/etc/") {
			return fmt.Errorf("%s.mount는 /var·/etc 자체이거나 그 아래여야 합니다(with_mount_unit 제약): %q", where, a.Mount)
		}
		if seenMount[a.Mount] {
			return fmt.Errorf("%s.mount가 다른 배열과 중복됩니다: %q", where, a.Mount)
		}
		seenMount[a.Mount] = true

		if !raidFormats[a.Format] {
			return fmt.Errorf("%s.format은 xfs, ext4, btrfs 중 하나여야 합니다: %q", where, a.Format)
		}

		if a.Spares < 0 {
			return fmt.Errorf("%s.spares는 0 이상이어야 합니다: %d", where, a.Spares)
		}
		if a.Level == "raid0" && a.Spares > 0 {
			return fmt.Errorf("%s: raid0은 스페어를 가질 수 없습니다", where)
		}
		if len(a.Devices) == 0 {
			return fmt.Errorf("%s.devices가 비어 있습니다", where)
		}
		if a.Spares >= len(a.Devices) {
			return fmt.Errorf("%s.spares(%d)는 devices 수(%d)보다 작아야 합니다", where, a.Spares, len(a.Devices))
		}
		active := len(a.Devices) - a.Spares
		if active < min {
			return fmt.Errorf("%s: %s는 활성 디스크가 최소 %d개 필요합니다(현재 %d개, spares 제외)",
				where, a.Level, min, active)
		}
		if a.Level == "raid10" && active%2 != 0 {
			return fmt.Errorf("%s: raid10은 활성 디스크 수가 짝수여야 합니다(현재 %d개) — 한 장이 남습니다",
				where, active)
		}

		cleanOS := path.Clean(p.Disk.OSDisk)
		seenInArray := map[string]bool{}
		for _, dev := range a.Devices {
			if dev == "" {
				return fmt.Errorf("%s.devices에 빈 값이 있습니다", where)
			}
			if !strings.HasPrefix(dev, "/dev/") || strings.ContainsAny(dev, " \t") {
				return fmt.Errorf("%s.devices 항목은 /dev/로 시작하는 공백 없는 경로여야 합니다: %q", where, dev)
			}
			// 비정규 경로를 거부해 "같은 디스크를 다른 문자열로" 우회하는
			// (예: /dev/disk/by-path/./osdisk) 보호 회피를 막습니다. 정규화
			// 비교로 OS 디스크 일치도 신뢰할 수 있게 합니다.
			if path.Clean(dev) != dev {
				return fmt.Errorf("%s.devices 항목은 정규화된 경로여야 합니다(./ .. // 등 불가): %q", where, dev)
			}
			// OS 디스크와 그 파티션(osDisk-partN, osDiskpN 등)은 거부합니다.
			// 가장 위험한 경우이므로 먼저, 정규화된 OS 경로로 검사합니다.
			if isOSDiskOrPartition(dev, cleanOS) {
				return fmt.Errorf("%s.devices에 OS 디스크(disk.osDisk) 또는 그 파티션이 포함되어 있습니다: %q — RAID 대상에서 제외하세요", where, dev)
			}
			// 도구가 디스크를 직접 파티셔닝하므로 전체 디스크만 허용합니다.
			// by-path의 -partN뿐 아니라 sda1/vda1/nvme…p1/mmcblk…p1 등 흔한
			// 파티션 표기도 거부합니다(파티션을 다시 파티셔닝하지 않도록).
			if looksLikePartition(dev) {
				return fmt.Errorf("%s.devices 항목은 전체 디스크여야 합니다(파티션 불가): %q — 도구가 디스크를 직접 파티셔닝합니다", where, dev)
			}
			if seenInArray[dev] {
				return fmt.Errorf("%s.devices에 같은 디스크가 중복됩니다: %q", where, dev)
			}
			seenInArray[dev] = true
			if seenDevice[dev] {
				return fmt.Errorf("%s.devices의 디스크가 다른 배열에도 쓰입니다: %q", where, dev)
			}
			seenDevice[dev] = true
		}

		if err := validateRAIDOptions(where, a.Options); err != nil {
			return err
		}
	}
	return nil
}

// containerStorageMount는 컨테이너 저장소 경로입니다. 이 경로 자체 또는 이를
// 포함하는 상위 경로(/var, /var/lib)에 마운트하면 별도 하위 마운트가 없는 한
// 컨테이너 저장소가 그 파일시스템에 놓이므로 prjquota 기본값을 적용합니다.
const containerStorageMount = "/var/lib/containers"

// coversContainerStorage는 mount가 컨테이너 저장소(/var/lib/containers)이거나
// 이를 포함하는 상위 경로인지입니다.
func coversContainerStorage(mount string) bool {
	m := path.Clean(mount)
	return m == containerStorageMount || strings.HasPrefix(containerStorageMount, m+"/")
}

// osPartitionSuffixRe는 OS 디스크 경로 뒤에 붙은 파티션 접미사를 봅니다.
// 모호한 맨숫자 접미사(nvme 네임스페이스 -nvme-10 등)는 제외하려고 -part
// 또는 p 접두사를 요구합니다.
var osPartitionSuffixRe = regexp.MustCompile(`^(-part|p)[0-9]+$`)

// isOSDiskOrPartition은 dev가 OS 디스크이거나 그 파티션인지 봅니다.
// osDisk는 정규화된(path.Clean) 경로를 전달받습니다.
func isOSDiskOrPartition(dev, osDisk string) bool {
	if osDisk == "" {
		return false
	}
	if dev == osDisk {
		return true
	}
	if strings.HasPrefix(dev, osDisk) {
		return osPartitionSuffixRe.MatchString(dev[len(osDisk):])
	}
	return false
}

// raidPartitionRes는 디바이스 경로의 마지막 요소가 파티션처럼 보이는지
// 판단하는 패턴들입니다. 전체 디스크(whole disk)만 허용하기 위한 것으로,
// 흔한 장치 명명 규칙의 파티션 표기를 담습니다.
var raidPartitionRes = []*regexp.Regexp{
	regexp.MustCompile(`-part[0-9]+$`),                 // by-path 등: ...-part1
	regexp.MustCompile(`^nvme[0-9]+n[0-9]+p[0-9]+$`),   // /dev/nvme0n1p1
	regexp.MustCompile(`^mmcblk[0-9]+p[0-9]+$`),        // /dev/mmcblk0p1
	regexp.MustCompile(`^loop[0-9]+p[0-9]+$`),          // /dev/loop0p1
	regexp.MustCompile(`^(sd|vd|hd|xvd)[a-z]+[0-9]+$`), // /dev/sda1, vda1, ...
}

// partitionOnlyDirs는 파티션만 존재하는 /dev/disk 하위 네임스페이스입니다.
// 이 아래 경로는 마지막 요소 형태와 무관하게(by-partlabel/root 등) 항상
// 파티션을 가리킵니다.
var partitionOnlyDirs = []string{
	"/dev/disk/by-partlabel/",
	"/dev/disk/by-partuuid/",
}

// looksLikePartition은 dev가 전체 디스크가 아니라 파티션으로 보이는지입니다.
// by-partlabel/by-partuuid 네임스페이스는 경로 자체로 파티션이고, 그 밖에는
// 경로의 마지막 요소 형태(-partN, nvme…pN, sdaN 등)로 판정합니다.
func looksLikePartition(dev string) bool {
	for _, dir := range partitionOnlyDirs {
		if strings.HasPrefix(dev, dir) {
			return true
		}
	}
	base := path.Base(dev)
	for _, re := range raidPartitionRes {
		if re.MatchString(base) {
			return true
		}
	}
	return false
}

// 허용 옵션의 값 요구 방식입니다.
type optValueMode int

const (
	valRequired optValueMode = iota // --flag=value (비어 있지 않은 값 필수)
	valNone                         // --flag (값 불가)
	valOptional                     // --flag 또는 --flag=value
)

// raidAllowedOptions는 허용하는 mdadm 추가 옵션과 그 값 요구 방식입니다.
// 안전을 위해 거부 목록이 아니라 허용 목록으로 제한합니다. 선언값과 겹치는
// --level/--raid-devices/--spare-devices와 그 별칭(--raid-disks 등)·축약
// (--raid-dev)·단축·묶음형(-vn3)은 모두 목록에 없으므로 자동으로 거부됩니다.
// 값 유무도 mdadm 규칙에 맞춰 검사해, 노드 부팅 후 mdadm 단계에서야 실패하는
// 것을 막습니다.
var raidAllowedOptions = map[string]optValueMode{
	"chunk":              valRequired,
	"metadata":           valRequired,
	"layout":             valRequired,
	"bitmap":             valRequired,
	"bitmap-chunk":       valRequired,
	"name":               valRequired,
	"consistency-policy": valRequired,
	"assume-clean":       valNone,
	"write-behind":       valOptional,
}

// validateRAIDOptions는 mdadm 추가 옵션을 허용 목록으로 제한합니다. 각 항목은
// --flag 또는 --flag=value 형식이어야 하며(단축·묶음형 불가), 이름이 허용
// 목록에 있어야 하고, 옵션별 값 요구 방식을 지켜야 하며, 값에 경로(/)를 넣을
// 수 없습니다. 이렇게 해서 디바이스 경로를 인자로 끼워 넣거나 선언한 레벨·
// 디스크 수와 충돌하는 옵션, 또는 mdadm이 거부할 값 형식을 막습니다.
func validateRAIDOptions(where string, options []string) error {
	for _, opt := range options {
		if opt == "" {
			return fmt.Errorf("%s.options에 빈 값이 있습니다", where)
		}
		if !strings.HasPrefix(opt, "--") {
			return fmt.Errorf("%s.options 항목은 --flag 또는 --flag=value 형식이어야 합니다(단축형·묶음형·위치 인자 불가): %q", where, opt)
		}
		if strings.ContainsAny(opt, " \t") {
			return fmt.Errorf("%s.options 항목에 공백이 있으면 안 됩니다(--flag=value 형식을 쓰세요): %q", where, opt)
		}
		body := opt[2:]
		name, value, hasEq := body, "", false
		if i := strings.IndexByte(body, '='); i >= 0 {
			name, value, hasEq = body[:i], body[i+1:], true
		}
		mode, ok := raidAllowedOptions[name]
		if !ok {
			return fmt.Errorf("%s.options에 허용되지 않는 mdadm 옵션입니다(허용: --chunk, --metadata, --layout, --bitmap, --bitmap-chunk, --assume-clean, --name, --consistency-policy, --write-behind): %q", where, opt)
		}
		switch mode {
		case valRequired:
			if !hasEq || value == "" {
				return fmt.Errorf("%s.options의 %q에는 값이 필요합니다(--%s=value 형식): %q", where, "--"+name, name, opt)
			}
		case valNone:
			if hasEq {
				return fmt.Errorf("%s.options의 %q는 값을 받지 않습니다: %q", where, "--"+name, opt)
			}
		case valOptional:
			if hasEq && value == "" {
				return fmt.Errorf("%s.options의 %q에 빈 값을 쓸 수 없습니다: %q", where, "--"+name, opt)
			}
		}
		if strings.Contains(value, "/") {
			return fmt.Errorf("%s.options 값에 경로(/)를 넣을 수 없습니다: %q", where, opt)
		}
	}
	return nil
}

// Dir는 pathset 디렉터리 절대 경로입니다.
func (p *Pathset) Dir() string { return p.dir }

// NodesCSV는 nodes.csv 절대 경로입니다.
func (p *Pathset) NodesCSV() string { return filepath.Join(p.dir, p.Files.Nodes) }

// NICsCSV는 nics.csv 절대 경로입니다.
func (p *Pathset) NICsCSV() string { return filepath.Join(p.dir, p.Files.NICs) }

// IDRACsCSV는 idracs.csv 절대 경로입니다.
func (p *Pathset) IDRACsCSV() string { return filepath.Join(p.dir, p.Files.IDRACs) }

// ButanePath는 Butane 파일 절대 경로입니다. 설정하지 않았으면 빈 문자열입니다.
func (p *Pathset) ButanePath() string {
	if p.Butane == "" {
		return ""
	}
	if filepath.IsAbs(p.Butane) {
		return filepath.Clean(p.Butane)
	}
	return filepath.Join(p.dir, p.Butane)
}

// NetworkYAMLDir는 network.source가 copy일 때 원본 YAML 디렉터리입니다.
func (p *Pathset) NetworkYAMLDir() string {
	if filepath.IsAbs(p.Network.SourceDir) {
		return filepath.Clean(p.Network.SourceDir)
	}
	return filepath.Join(p.dir, p.Network.SourceDir)
}

// InventoryDir는 iDRAC 인벤토리 결과를 저장할 디렉터리입니다.
func (p *Pathset) InventoryDir() string { return filepath.Join(p.dir, "inventory") }

// RouteInterface는 기본 경로의 next-hop 인터페이스 이름입니다.
func (p *Pathset) RouteInterface() string {
	if p.Network.Bonding {
		return p.Network.Bond.Name
	}
	return p.Network.ActiveNIC
}
