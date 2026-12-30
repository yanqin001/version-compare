package versionrange

import (
	"errors"
	"testing"

	versioncompare "github.com/yanqin001/version-compare"
)

// TestNormalPatchAliases 验证紧贴和分隔写法等价，补丁号按数字比较，历史包装可有可无。
func TestNormalPatchAliases(t *testing.T) {
	for _, prefix := range []string{"", "V_"} {
		cl := Classification{RangeType: TypeVersion, VersionScheme: SchemeNormal, VersionPrefix: prefix}
		c, err := NewComparator(cl)
		if err != nil {
			t.Fatal(err)
		}
		for _, cmp := range []*Comparator{c, c.ForRange("7.3p1", "10.6p2"), c.ForRange("V_7_3_P1", "V_10_6_P2"), c.ForRange("V_7_3_P1", "10.6p2")} {
			for _, tag := range []string{"V_10_6_P2", "v_10_6_p02", "10.6_P2", "10.6.p2", "10_6_p2", "v10.6.P2", "10.6p2"} {
				for _, tc := range []struct {
					other string
					want  int
				}{{"10.6p2", 0}, {"10.6p1", 1}, {"V_10_6_P10", -1}, {"10.7p1", -1}} {
					got, err := cmp.Compare(tag, tc.other)
					reverse, revErr := cmp.Compare(tc.other, tag)
					if err != nil || revErr != nil || got != tc.want || reverse != -tc.want {
						t.Fatalf("%s vs %s: %d/%d %v %v", tag, tc.other, got, reverse, err, revErr)
					}
				}
				if !cmp.InBranch(tag, "10.6") {
					t.Fatalf("分支提取失败 %s", tag)
				}
			}
		}
		if err := cl.ValidateRange("V_10_6_P2", "10.6p2", false); !errors.Is(err, versioncompare.ErrInvalidExpression) {
			t.Fatalf("未拒绝空区间: %v", err)
		}
		if err := cl.ValidateRange("10.6p2", "V_10_6_P2", true); err != nil {
			t.Fatal(err)
		}
	}
}

// TestPatchRangeIsolation 验证同一范围对于裸主版本保留边界原有的后缀顺序，避免影响其他生态及多段版本。
func TestPatchRangeIsolation(t *testing.T) {
	c, err := NewComparator(Classification{RangeType: TypeVersion, VersionScheme: SchemeNormal})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		end, left, right string
		want             int
	}{
		{"10.6", "V_10_6_P2", "10.6", -1},
		{"10.6", "10.6p2", "10.6", 1},
		{"V_10_6_P2", "10.6", "V_10_6_P2", 1},
		{"10.6p2", "10.6", "10.6p2", -1},
		{"8.8.15.p7", "8.8.15.p7", "8.8.15", -1},
		{"10.6p2", "10.6-p2", "10.6", -1},
		{"10.6p2", "r36-p1", "36", -1},
	} {
		cmp := c.ForRange("", tc.end)
		if got, err := cmp.Compare(tc.left, tc.right); err != nil || got != tc.want {
			t.Fatalf("上界 %s: %s vs %s = %d, %v", tc.end, tc.left, tc.right, got, err)
		}
	}
	for _, v := range []string{"", "_1_2_P1", "1.2.3.p1", "1.2-p1", "1.p1", "1..2.p1", "1.2.p", "1.2.p1.1", "V_1_2_P1-rc1", "feature/1.2.p1", "2.1.3-1.p02.ky10", "V_10_6_P2/branch"} {
		if got := patchCompact.normalizePatchTag(v); got != v {
			t.Fatalf("意外改写 %q 为 %q", v, got)
		}
	}
	for _, scheme := range []string{"maven", "pep440", "rpm", "dpkg", "apk", "alpm", "rubygems"} {
		other, err := NewComparator(Classification{RangeType: TypeVersion, VersionScheme: scheme})
		if err != nil || other.ForRange("", "10.6p2") != other {
			t.Fatalf("不应改变 %s 策略: %v", scheme, err)
		}
	}
}

// BenchmarkPatchRangeCompare 记录复用区间比较器时，普通数字、标准补丁与别名标签的耗时和分配。
func BenchmarkPatchRangeCompare(b *testing.B) {
	c, err := NewComparator(Classification{RangeType: TypeVersion, VersionScheme: SchemeNormal})
	if err != nil {
		b.Fatal(err)
	}
	for _, pair := range [][2]string{{"10.5", "10.6"}, {"10.6p1", "10.6p2"}, {"V_10_6_P2", "10.6p2"}} {
		b.Run(pair[0], func(b *testing.B) {
			cmp := c.ForRange("", pair[1])
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := cmp.Compare(pair[0], pair[1]); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
