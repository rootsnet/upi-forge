package config

import (
	"fmt"
	"strings"

	"upi-forge/internal/yamlx"
)

// raidButaneVariant/Version은 생성 Butane의 스펙입니다. fcos 1.6.0은
// Ignition 3.5.0을 렌더하며, 이는 worker pointer 템플릿의 버전과 같아야
// 병합됩니다(ignition.MergeButane이 버전 일치를 강제).
const (
	raidButaneVariant = "fcos"
	raidButaneVersion = "1.6.0"
)

// RAIDButane는 disk.raid 설정으로 Butane(fcos 1.6.0) 문서를 생성합니다.
// 각 디바이스를 단일 파티션으로 나눈 뒤 그 파티션들을 묶어 mdraid 배열을
// 만들고, 파일시스템과 mount 유닛(with_mount_unit)을 구성합니다. Validate를
// 통과한 설정을 전제로 하며, 결과는 기존 Butane 병합 경로(MergeButane)로
// 처리됩니다. 모든 문자열 값은 yamlx.Quote로 안전하게 따옴표 처리합니다.
func (p *Pathset) RAIDButane() (string, error) {
	if len(p.Disk.RAID) == 0 {
		return "", fmt.Errorf("disk.raid가 비어 있습니다")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "variant: %s\n", raidButaneVariant)
	fmt.Fprintf(&b, "version: %s\n", raidButaneVersion)
	b.WriteString("storage:\n")

	// 1) 각 디바이스를 단일 파티션으로 나눕니다(기존 데이터 제거).
	b.WriteString("  disks:\n")
	for _, a := range p.Disk.RAID {
		for i, dev := range a.Devices {
			b.WriteString("    - device: " + yamlx.Quote(dev) + "\n")
			b.WriteString("      wipe_table: true\n")
			b.WriteString("      partitions:\n")
			b.WriteString("        - label: " + yamlx.Quote(raidPartLabel(a.Name, i)) + "\n")
			b.WriteString("          number: 1\n")
		}
	}

	// 2) 파티션들을 묶어 mdraid 배열을 만듭니다.
	b.WriteString("  raid:\n")
	for _, a := range p.Disk.RAID {
		b.WriteString("    - name: " + yamlx.Quote(a.Name) + "\n")
		b.WriteString("      level: " + yamlx.Quote(a.Level) + "\n")
		if a.Spares > 0 {
			fmt.Fprintf(&b, "      spares: %d\n", a.Spares)
		}
		b.WriteString("      devices:\n")
		for i := range a.Devices {
			b.WriteString("        - " + yamlx.Quote("/dev/disk/by-partlabel/"+raidPartLabel(a.Name, i)) + "\n")
		}
		if len(a.Options) > 0 {
			b.WriteString("      options:\n")
			for _, opt := range a.Options {
				b.WriteString("        - " + yamlx.Quote(opt) + "\n")
			}
		}
	}

	// 3) 파일시스템과 mount 유닛을 구성합니다.
	b.WriteString("  filesystems:\n")
	for _, a := range p.Disk.RAID {
		b.WriteString("    - device: " + yamlx.Quote("/dev/md/"+a.Name) + "\n")
		b.WriteString("      format: " + yamlx.Quote(a.Format) + "\n")
		b.WriteString("      path: " + yamlx.Quote(a.Mount) + "\n")
		b.WriteString("      wipe_filesystem: true\n")
		b.WriteString("      with_mount_unit: true\n")
		if len(a.MountOptions) > 0 {
			b.WriteString("      mount_options:\n")
			for _, mo := range a.MountOptions {
				b.WriteString("        - " + yamlx.Quote(mo) + "\n")
			}
		}
	}
	return b.String(), nil
}

// raidPartLabel은 배열 이름과 디스크 순번으로 고유한 파티션 라벨을 만듭니다.
// 이름이 배열마다 고유하므로(Validate 보장) 라벨도 전체에서 고유합니다.
func raidPartLabel(name string, i int) string {
	return fmt.Sprintf("%s-%d", name, i+1)
}
