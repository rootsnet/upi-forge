package config_test

import (
	"path/filepath"
	"strings"
	"testing"

	"upi-forge/internal/config"
)

// loadRAID는 주어진 disk 섹션으로 pathset을 로드합니다. disk는 "disk:"부터
// 시작하는 전체 블록입니다(osDisk와 raid 포함).
func loadRAID(t *testing.T, disk string) (*config.Pathset, error) {
	t.Helper()
	body := "name: \"pathset-3\"\n" + disk + `
network:
  gateway: "192.0.2.1"
  dns:
    - "192.0.2.7"
  bonding: false
  activeNIC: "eno1np0"
`
	root := writeTree(t, map[string]string{
		"upi-forge.yaml":                  minimalConfig,
		"pathsets/pathset-3/pathset.yaml": body,
	})
	cfg, err := config.Load(filepath.Join(root, "upi-forge.yaml"))
	if err != nil {
		t.Fatalf("Load 실패: %v", err)
	}
	return cfg.LoadPathset()
}

const validRAIDDisk = `disk:
  osDisk: "/dev/disk/by-path/osdisk"
  raid:
    - name: "data"
      level: "raid10"
      mount: "/var/lib/containers"
      devices:
        - "/dev/disk/by-path/d1"
        - "/dev/disk/by-path/d2"
        - "/dev/disk/by-path/d3"
        - "/dev/disk/by-path/d4"
`

func TestRAIDDecodeDefaultsAndButane(t *testing.T) {
	ps, err := loadRAID(t, validRAIDDisk)
	if err != nil {
		t.Fatalf("LoadPathset 실패: %v", err)
	}
	if len(ps.Disk.RAID) != 1 {
		t.Fatalf("raid 배열 수: got %d want 1", len(ps.Disk.RAID))
	}
	a := ps.Disk.RAID[0]
	if a.Name != "data" || a.Level != "raid10" || a.Mount != "/var/lib/containers" {
		t.Errorf("raid 디코드: %+v", a)
	}
	if a.Format != "xfs" {
		t.Errorf("format 기본값은 xfs여야 합니다: %q", a.Format)
	}
	if len(a.Devices) != 4 {
		t.Errorf("devices 수: got %d want 4", len(a.Devices))
	}

	got, err := ps.RAIDButane()
	if err != nil {
		t.Fatalf("RAIDButane 실패: %v", err)
	}
	want := `variant: fcos
version: 1.6.0
storage:
  disks:
    - device: "/dev/disk/by-path/d1"
      wipe_table: true
      partitions:
        - label: "data-1"
          number: 1
    - device: "/dev/disk/by-path/d2"
      wipe_table: true
      partitions:
        - label: "data-2"
          number: 1
    - device: "/dev/disk/by-path/d3"
      wipe_table: true
      partitions:
        - label: "data-3"
          number: 1
    - device: "/dev/disk/by-path/d4"
      wipe_table: true
      partitions:
        - label: "data-4"
          number: 1
  raid:
    - name: "data"
      level: "raid10"
      devices:
        - "/dev/disk/by-partlabel/data-1"
        - "/dev/disk/by-partlabel/data-2"
        - "/dev/disk/by-partlabel/data-3"
        - "/dev/disk/by-partlabel/data-4"
  filesystems:
    - device: "/dev/md/data"
      format: "xfs"
      path: "/var/lib/containers"
      wipe_filesystem: true
      with_mount_unit: true
      mount_options:
        - "defaults"
        - "prjquota"
`
	if got != want {
		t.Errorf("생성 Butane이 다릅니다:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

// spares와 options가 생성 Butane에 반영되어야 합니다.
func TestRAIDButaneSparesAndOptions(t *testing.T) {
	disk := `disk:
  osDisk: "/dev/disk/by-path/osdisk"
  raid:
    - name: "data"
      level: "raid6"
      mount: "/var/data"
      format: "ext4"
      spares: 1
      options:
        - "--chunk=512"
      devices:
        - "/dev/disk/by-path/d1"
        - "/dev/disk/by-path/d2"
        - "/dev/disk/by-path/d3"
        - "/dev/disk/by-path/d4"
        - "/dev/disk/by-path/d5"
`
	ps, err := loadRAID(t, disk)
	if err != nil {
		t.Fatalf("LoadPathset 실패: %v", err)
	}
	got, err := ps.RAIDButane()
	if err != nil {
		t.Fatalf("RAIDButane 실패: %v", err)
	}
	for _, sub := range []string{
		"level: \"raid6\"",
		"spares: 1",
		"options:",
		"- \"--chunk=512\"",
		"format: \"ext4\"",
		"path: \"/var/data\"",
		"- \"/dev/disk/by-partlabel/data-5\"",
	} {
		if !strings.Contains(got, sub) {
			t.Errorf("생성 Butane에 %q가 없습니다:\n%s", sub, got)
		}
	}
}

// 컨테이너 저장소가 아닌 마운트는 mountOptions 기본값이 붙지 않고, 명시한
// mountOptions는 생성 Butane에 반영되어야 합니다.
func TestRAIDMountOptions(t *testing.T) {
	// /var/data(컨테이너 저장소 아님) + mountOptions 없음 → mount_options 없음
	ps, err := loadRAID(t, raidDisk("raid1", "/var/data", 0, "d1", "d2"))
	if err != nil {
		t.Fatalf("LoadPathset 실패: %v", err)
	}
	got, err := ps.RAIDButane()
	if err != nil {
		t.Fatalf("RAIDButane 실패: %v", err)
	}
	if strings.Contains(got, "mount_options") {
		t.Errorf("컨테이너 저장소가 아니면 mount_options가 없어야 합니다:\n%s", got)
	}

	// 명시한 mountOptions는 반영
	disk := `disk:
  osDisk: "/dev/disk/by-path/osdisk"
  raid:
    - name: "data"
      level: "raid1"
      mount: "/var/data"
      mountOptions:
        - "noatime"
      devices:
        - "/dev/disk/by-path/d1"
        - "/dev/disk/by-path/d2"
`
	ps2, err := loadRAID(t, disk)
	if err != nil {
		t.Fatalf("LoadPathset 실패: %v", err)
	}
	got2, err := ps2.RAIDButane()
	if err != nil {
		t.Fatalf("RAIDButane 실패: %v", err)
	}
	if !strings.Contains(got2, "mount_options:") || !strings.Contains(got2, "- \"noatime\"") {
		t.Errorf("명시한 mountOptions가 반영되어야 합니다:\n%s", got2)
	}
}

// 컨테이너 저장소를 포함하는 상위 마운트(/var, /var/lib)와 그 경로 자체는
// prjquota 기본값이 붙고, 포함하지 않는 마운트(/var/log)는 붙지 않아야 합니다.
func TestRAIDContainerStoragePrjquota(t *testing.T) {
	covers := map[string]bool{
		"/var":                true,
		"/var/lib":            true,
		"/var/lib/containers": true,
		"/var/log":            false,
		"/var/lib/other":      false,
		"/etc/foo":            false,
	}
	for mount, want := range covers {
		ps, err := loadRAID(t, raidDisk("raid1", mount, 0, "d1", "d2"))
		if err != nil {
			t.Fatalf("mount %q: LoadPathset 실패: %v", mount, err)
		}
		got, err := ps.RAIDButane()
		if err != nil {
			t.Fatalf("mount %q: RAIDButane 실패: %v", mount, err)
		}
		has := strings.Contains(got, "- \"prjquota\"")
		if has != want {
			t.Errorf("mount %q: prjquota 기본값 적용 got=%t want=%t\n%s", mount, has, want, got)
		}
	}
}

// prjquota 기본값은 검증된 XFS 구성에만 자동 적용되어야 합니다. btrfs는
// prjquota를 지원하지 않고(노드 마운트 실패), ext4는 프로젝트 쿼터 기능
// 설정이 필요하므로 자동 적용에서 제외합니다.
func TestRAIDPrjquotaFormatAware(t *testing.T) {
	cases := map[string]bool{"xfs": true, "btrfs": false, "ext4": false}
	for format, wantPrjquota := range cases {
		disk := `disk:
  osDisk: "/dev/disk/by-path/osdisk"
  raid:
    - name: "containers"
      level: "raid1"
      mount: "/var/lib/containers"
      format: "` + format + `"
      devices:
        - "/dev/disk/by-path/d1"
        - "/dev/disk/by-path/d2"
`
		ps, err := loadRAID(t, disk)
		if err != nil {
			t.Fatalf("format %s: LoadPathset 실패: %v", format, err)
		}
		got, err := ps.RAIDButane()
		if err != nil {
			t.Fatalf("format %s: RAIDButane 실패: %v", format, err)
		}
		has := strings.Contains(got, "- \"prjquota\"")
		if has != wantPrjquota {
			t.Errorf("format %s + /var/lib/containers: prjquota got=%t want=%t\n%s", format, has, wantPrjquota, got)
		}
	}
}

// 디스크 수 부족/과잉, OS 디스크 혼입, 중복, 레벨·형식 오류 등을 설정 로드
// 시점에 잡아야 합니다.
func TestRAIDValidation(t *testing.T) {
	cases := map[string]struct {
		disk string
		want string
	}{
		"raid5 디스크 부족(2개)": {
			disk: raidDisk("raid5", "/var/m", 0, "d1", "d2"),
			want: "활성 디스크가 최소 3개",
		},
		"raid10 홀수(한 장 남음)": {
			disk: raidDisk("raid10", "/var/m", 0, "d1", "d2", "d3", "d4", "d5"),
			want: "짝수",
		},
		"OS 디스크 혼입": {
			disk: raidDisk("raid1", "/var/m", 0, "osdisk", "d2"),
			want: "OS 디스크",
		},
		"배열 내 중복 디스크": {
			disk: raidDisk("raid1", "/var/m", 0, "d1", "d1"),
			want: "같은 디스크가 중복",
		},
		"알 수 없는 레벨": {
			disk: raidDisk("raidX", "/var/m", 0, "d1", "d2"),
			want: "level은",
		},
		"알 수 없는 형식": {
			disk: `disk:
  osDisk: "/dev/disk/by-path/osdisk"
  raid:
    - name: "data"
      level: "raid1"
      mount: "/var/m"
      format: "zfs"
      devices:
        - "/dev/disk/by-path/d1"
        - "/dev/disk/by-path/d2"
`,
			want: "format은",
		},
		"raid0에 스페어": {
			disk: raidDisk("raid0", "/var/m", 1, "d1", "d2"),
			want: "raid0은 스페어",
		},
		"spares가 devices 이상": {
			disk: raidDisk("raid1", "/var/m", 2, "d1", "d2"),
			want: "보다 작아야",
		},
		"상대 경로 mount": {
			disk: raidDisk("raid1", "relative", 0, "d1", "d2"),
			want: "/var·/etc 자체이거나",
		},
		"mount 범위 밖(/data)": {
			disk: raidDisk("raid1", "/data", 0, "d1", "d2"),
			want: "/var·/etc 자체이거나",
		},
		"mount 비정규 경로": {
			disk: raidDisk("raid1", "/var/./x", 0, "d1", "d2"),
			want: "정규화된 절대 경로",
		},
		"OS 디스크 파티션 혼입(-part)": {
			disk: raidDisk("raid1", "/var/m", 0, "osdisk-part1", "d2"),
			want: "OS 디스크(disk.osDisk) 또는 그 파티션",
		},
		"OS 디스크 파티션 혼입(p접미사)": {
			disk: raidDisk("raid1", "/var/m", 0, "osdiskp1", "d2"),
			want: "OS 디스크(disk.osDisk) 또는 그 파티션",
		},
		"비정규 경로로 OS 디스크 우회": {
			// osDisk에 ./가 있어 문자열이 달라도 같은 디스크 → 정규화 비교로 거부.
			disk: `disk:
  osDisk: "/dev/disk/by-path/./osdisk"
  raid:
    - name: "data"
      level: "raid1"
      mount: "/var/m"
      devices:
        - "/dev/disk/by-path/osdisk"
        - "/dev/disk/by-path/d2"
`,
			want: "OS 디스크(disk.osDisk) 또는 그 파티션",
		},
		"비정규 디바이스 경로": {
			disk: raidDisk("raid1", "/var/m", 0, "./d1", "d2"),
			want: "정규화된 경로",
		},
		"파티션 디바이스(by-path -part)": {
			disk: raidDisk("raid1", "/var/m", 0, "d1-part1", "d2"),
			want: "전체 디스크여야 합니다",
		},
		"파티션 디바이스(sda1)": {
			disk: rawDisk("raid1", "/var/m", "/dev/sdb", "/dev/sda1", "/dev/sdc"),
			want: "전체 디스크여야 합니다",
		},
		"파티션 디바이스(nvme p1)": {
			disk: rawDisk("raid1", "/var/m", "/dev/sdb", "/dev/nvme1n1p1", "/dev/sdc"),
			want: "전체 디스크여야 합니다",
		},
		"옵션에 디바이스 경로(위치 인자)": {
			disk: raidWithOptions("raid1", "/var/m", []string{"/dev/disk/by-path/osdisk"}, "d1", "d2"),
			want: "형식이어야 합니다",
		},
		"옵션 충돌 플래그(--spare-devices)": {
			disk: raidWithOptions("raid1", "/var/m", []string{"--spare-devices=1"}, "d1", "d2"),
			want: "허용되지 않는",
		},
		"옵션 별칭(--raid-disks)": {
			disk: raidWithOptions("raid1", "/var/m", []string{"--raid-disks=3"}, "d1", "d2"),
			want: "허용되지 않는",
		},
		"옵션 별칭(--spare-disks)": {
			disk: raidWithOptions("raid1", "/var/m", []string{"--spare-disks=1"}, "d1", "d2"),
			want: "허용되지 않는",
		},
		"옵션 축약(--raid-dev)": {
			disk: raidWithOptions("raid1", "/var/m", []string{"--raid-dev=3"}, "d1", "d2"),
			want: "허용되지 않는",
		},
		"옵션 묶음형(-vn3)": {
			disk: raidWithOptions("raid1", "/var/m", []string{"-vn3"}, "d1", "d2"),
			want: "형식이어야 합니다",
		},
		"옵션 단축형(-x1)": {
			disk: raidWithOptions("raid1", "/var/m", []string{"-x1"}, "d1", "d2"),
			want: "형식이어야 합니다",
		},
		"옵션 두 항목(--chunk 512)": {
			disk: raidWithOptions("raid1", "/var/m", []string{"--chunk", "512"}, "d1", "d2"),
			want: "값이 필요합니다",
		},
		"옵션 값 누락(--chunk)": {
			disk: raidWithOptions("raid1", "/var/m", []string{"--chunk"}, "d1", "d2"),
			want: "값이 필요합니다",
		},
		"옵션 빈 값(--chunk=)": {
			disk: raidWithOptions("raid1", "/var/m", []string{"--chunk="}, "d1", "d2"),
			want: "값이 필요합니다",
		},
		"옵션 값 불가(--assume-clean=true)": {
			disk: raidWithOptions("raid1", "/var/m", []string{"--assume-clean=true"}, "d1", "d2"),
			want: "값을 받지 않습니다",
		},
		"옵션 값에 경로(/)": {
			disk: raidWithOptions("raid1", "/var/m", []string{"--bitmap=/dev/x"}, "d1", "d2"),
			want: "경로(/)를 넣을 수 없습니다",
		},
		"by-partlabel 파티션 경로": {
			disk: rawDisk("raid1", "/var/m", "/dev/sdb", "/dev/disk/by-partlabel/root", "/dev/sdc"),
			want: "전체 디스크여야 합니다",
		},
		"by-partuuid 파티션 경로": {
			disk: rawDisk("raid1", "/var/m", "/dev/sdb", "/dev/disk/by-partuuid/11111111-2222-3333-4444-555555555555", "/dev/sdc"),
			want: "전체 디스크여야 합니다",
		},
		"항목의 오타 키": {
			disk: `disk:
  osDisk: "/dev/disk/by-path/osdisk"
  raid:
    - name: "data"
      level: "raid1"
      mount: "/var/m"
      devicez:
        - "/dev/disk/by-path/d1"
`,
			want: "알 수 없는 설정 키",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := loadRAID(t, tc.disk)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("%q를 포함한 오류여야 합니다: %v", tc.want, err)
			}
		})
	}
}

// 배열 간 중복(이름·mount·디스크)도 잡아야 합니다.
func TestRAIDValidationAcrossArrays(t *testing.T) {
	cases := map[string]struct {
		disk string
		want string
	}{
		"이름 중복": {
			disk: twoArrays("data", "/var/a", "da1", "da2", "data", "/var/b", "db1", "db2"),
			want: "name이 다른 배열과 중복",
		},
		"mount 중복": {
			disk: twoArrays("one", "/var/same", "da1", "da2", "two", "/var/same", "db1", "db2"),
			want: "mount가 다른 배열과 중복",
		},
		"디스크가 두 배열에": {
			disk: twoArrays("one", "/var/a", "shared", "da2", "two", "/var/b", "shared", "db2"),
			want: "다른 배열에도 쓰입니다",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := loadRAID(t, tc.disk)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("%q를 포함한 오류여야 합니다: %v", tc.want, err)
			}
		})
	}
}

// raidDisk는 한 배열짜리 disk 블록을 만듭니다. 디바이스 이름 d는 by-path
// 접두사를 붙여 넣습니다("osdisk"는 OS 디스크와 같은 경로가 됩니다).
func raidDisk(level, mount string, spares int, devs ...string) string {
	var b strings.Builder
	b.WriteString("disk:\n  osDisk: \"/dev/disk/by-path/osdisk\"\n  raid:\n")
	b.WriteString("    - name: \"data\"\n")
	b.WriteString("      level: \"" + level + "\"\n")
	b.WriteString("      mount: \"" + mount + "\"\n")
	if spares > 0 {
		b.WriteString("      spares: " + itoa(spares) + "\n")
	}
	b.WriteString("      devices:\n")
	for _, d := range devs {
		b.WriteString("        - \"/dev/disk/by-path/" + d + "\"\n")
	}
	return b.String()
}

// rawDisk는 by-path 접두사 없이 원시 /dev 경로를 그대로 쓰는 disk 블록을
// 만듭니다(sda1·nvme…p1 등 특정 경로 형태를 시험할 때).
func rawDisk(level, mount, osDisk string, devs ...string) string {
	var b strings.Builder
	b.WriteString("disk:\n  osDisk: \"" + osDisk + "\"\n  raid:\n")
	b.WriteString("    - name: \"data\"\n")
	b.WriteString("      level: \"" + level + "\"\n")
	b.WriteString("      mount: \"" + mount + "\"\n")
	b.WriteString("      devices:\n")
	for _, d := range devs {
		b.WriteString("        - \"" + d + "\"\n")
	}
	return b.String()
}

// /var·/etc 자체와 그 아래 경로는 모두 허용되어야 합니다(with_mount_unit은
// Butane에서 /var·/etc를 허용).
func TestRAIDMountAllowsVarEtc(t *testing.T) {
	for _, m := range []string{"/var", "/etc", "/var/lib/containers", "/etc/foo"} {
		if _, err := loadRAID(t, raidDisk("raid1", m, 0, "d1", "d2")); err != nil {
			t.Errorf("mount %q는 허용되어야 합니다: %v", m, err)
		}
	}
}

// raidWithOptions는 한 배열에 mdadm options를 붙인 disk 블록을 만듭니다.
func raidWithOptions(level, mount string, options []string, devs ...string) string {
	b := raidDisk(level, mount, 0, devs...)
	var o strings.Builder
	o.WriteString("      options:\n")
	for _, opt := range options {
		o.WriteString("        - \"" + opt + "\"\n")
	}
	return b + o.String()
}

func twoArrays(n1, m1, a1, a2, n2, m2, b1, b2 string) string {
	return "disk:\n  osDisk: \"/dev/disk/by-path/osdisk\"\n  raid:\n" +
		arrayBlock(n1, m1, a1, a2) + arrayBlock(n2, m2, b1, b2)
}

func arrayBlock(name, mount, d1, d2 string) string {
	return "    - name: \"" + name + "\"\n" +
		"      level: \"raid1\"\n" +
		"      mount: \"" + mount + "\"\n" +
		"      devices:\n" +
		"        - \"/dev/disk/by-path/" + d1 + "\"\n" +
		"        - \"/dev/disk/by-path/" + d2 + "\"\n"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
