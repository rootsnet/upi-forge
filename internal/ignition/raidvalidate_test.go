package ignition_test

import (
	"context"
	"strings"
	"testing"
)

// disk.raid 생성분과 pathset Butane이 같은 md 이름을 정의하면(두 오버레이가
// 같은 storage.raid name을 더하면) 최종 검증에서 잡아야 합니다. 같은 Butane
// 결과를 두 번 병합해 충돌을 만듭니다.
func TestValidateRejectsDuplicateRAIDName(t *testing.T) {
	doc := renderedDoc(t)
	out := `{"ignition":{"version":"3.5.0"},"storage":{"raid":[` +
		`{"name":"data","level":"raid1","devices":["/dev/disk/by-partlabel/data-1","/dev/disk/by-partlabel/data-2"]}]}}`
	b := fakeButane(t, out)
	if err := doc.MergeButane(context.Background(), b, "a.bu"); err != nil {
		t.Fatalf("1차 병합 실패: %v", err)
	}
	if err := doc.MergeButane(context.Background(), b, "b.bu"); err != nil {
		t.Fatalf("2차 병합 실패: %v", err)
	}
	err := doc.Validate(mcsSource)
	if err == nil || !strings.Contains(err.Error(), "storage.raid name") {
		t.Errorf("중복 md 이름을 잡아야 합니다: %v", err)
	}
}

// 충돌이 없으면(이름이 다르면) 통과해야 합니다.
func TestValidateAllowsDistinctRAID(t *testing.T) {
	doc := renderedDoc(t)
	out := `{"ignition":{"version":"3.5.0"},"storage":{"raid":[` +
		`{"name":"data","level":"raid1","devices":["/dev/disk/by-partlabel/data-1","/dev/disk/by-partlabel/data-2"]}]}}`
	if err := doc.MergeButane(context.Background(), fakeButane(t, out), "a.bu"); err != nil {
		t.Fatalf("병합 실패: %v", err)
	}
	if err := doc.Validate(mcsSource); err != nil {
		t.Errorf("단일 raid 배열은 통과해야 합니다: %v", err)
	}
}

// 병합 후 충돌 검사: 파일시스템 device·systemd 유닛 이름·RAID 구성원·파티션
// 라벨 중복도 최종 검증에서 잡아야 합니다(개별 Butane은 유효해도 이어 붙인
// 문서는 유효하지 않을 수 있음).
func TestValidateRejectsMergeCollisions(t *testing.T) {
	cases := map[string]struct {
		out1, out2 string
		want       string
	}{
		"파일시스템 device 중복": {
			out1: `{"ignition":{"version":"3.5.0"},"storage":{"filesystems":[{"device":"/dev/md/data","format":"xfs","path":"/var/a"}]}}`,
			out2: `{"ignition":{"version":"3.5.0"},"storage":{"filesystems":[{"device":"/dev/md/data","format":"ext4","path":"/var/b"}]}}`,
			want: "storage.filesystems device",
		},
		"systemd 유닛 이름 중복": {
			out1: `{"ignition":{"version":"3.5.0"},"systemd":{"units":[{"name":"var-lib-containers.mount","enabled":true}]}}`,
			out2: `{"ignition":{"version":"3.5.0"},"systemd":{"units":[{"name":"var-lib-containers.mount","contents":"[Mount]\n"}]}}`,
			want: "systemd.units name",
		},
		"RAID 구성원 파티션 겹침": {
			out1: `{"ignition":{"version":"3.5.0"},"storage":{"raid":[{"name":"a","level":"raid1","devices":["/dev/disk/by-partlabel/shared-1","/dev/disk/by-partlabel/a-2"]}]}}`,
			out2: `{"ignition":{"version":"3.5.0"},"storage":{"raid":[{"name":"b","level":"raid1","devices":["/dev/disk/by-partlabel/shared-1","/dev/disk/by-partlabel/b-2"]}]}}`,
			want: "RAID 구성원 디바이스가 여러 배열에 겹칩니다",
		},
		"파티션 라벨 중복": {
			out1: `{"ignition":{"version":"3.5.0"},"storage":{"disks":[{"device":"/dev/x","partitions":[{"label":"data-1","number":1}]}]}}`,
			out2: `{"ignition":{"version":"3.5.0"},"storage":{"disks":[{"device":"/dev/y","partitions":[{"label":"data-1","number":1}]}]}}`,
			want: "파티션 라벨이 중복됩니다",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			doc := renderedDoc(t)
			if err := doc.MergeButane(context.Background(), fakeButane(t, tc.out1), "a.bu"); err != nil {
				t.Fatalf("1차 병합 실패: %v", err)
			}
			if err := doc.MergeButane(context.Background(), fakeButane(t, tc.out2), "b.bu"); err != nil {
				t.Fatalf("2차 병합 실패: %v", err)
			}
			err := doc.Validate(mcsSource)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("%q를 포함한 오류여야 합니다: %v", tc.want, err)
			}
		})
	}
}
