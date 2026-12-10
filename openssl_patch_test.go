package versioncompare

import (
	"errors"
	"testing"
)

// TestOpenSSLPatchLetters 验证历史 OpenSSL 补丁在两个比较模式下都遵守开闭边界和修复版本。
func TestOpenSSLPatchLetters(t *testing.T) {
	for _, kind := range []VersionKind{NormalVersion, GenericOSVersion} {
		for _, test := range []struct {
			name, expression string
			fixed            []FixedVersion
			matches          map[string]bool
		}{
			{
				name: "exclusive upper", expression: "[1.0.0,1.0.0m)",
				matches: map[string]bool{
					"0.9.8za": false, "1.0.0": true, "1.0.0a": true, "1.0.0l": true,
					"1.0.0m": false, "1.0.0m-1": false, "OpenSSL_1_0_0m": false, "1.0.0n": false,
				},
			},
			{
				name: "inclusive upper", expression: "[1.0.0l,1.0.0m]",
				matches: map[string]bool{"1.0.0": false, "1.0.0l": true, "1.0.0m": true, "1.0.0n": false},
			},
			{
				name: "numbered milestone", expression: "[1.0.0M1,1.0.0)",
				matches: map[string]bool{"1.0.0m1": true, "1.0.0": false, "1.0.0m": false},
			},
			{
				name: "fixed upper", expression: "[1.0.0,1.0.1)",
				fixed:   []FixedVersion{{Branch: "1.0.0", Version: "1.0.0m"}},
				matches: map[string]bool{"1.0.0": true, "1.0.0l": true, "1.0.0m": false},
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				matcher, err := Compile(test.expression, CompileOptions{
					Kind: kind, OpenSSLPatchLetters: true, FixedVersions: test.fixed,
				})
				if err != nil {
					t.Fatalf("Compile(kind=%d, %q) = %v", kind, test.expression, err)
				}
				for candidate, want := range test.matches {
					if got, err := matcher.Match(candidate); err != nil || got != want {
						t.Errorf("kind=%d Match(%q) = %v, %v, want %v", kind, candidate, got, err, want)
					}
				}
			})
		}
	}
}

// TestOpenSSLPatchLettersRequiresOptIn 验证普通产品和 OpenSSL 3.x 的 m 不会应用历史补丁规则。
func TestOpenSSLPatchLettersRequiresOptIn(t *testing.T) {
	for _, test := range []struct {
		expression string
		options    CompileOptions
	}{
		{"[1.0.0,1.0.0m)", CompileOptions{}},
		{"[3.0.0,3.0.0m)", CompileOptions{OpenSSLPatchLetters: true}},
	} {
		if _, err := Compile(test.expression, test.options); !errors.Is(err, ErrInvalidExpression) {
			t.Errorf("Compile(%q, %+v) = %v, want ErrInvalidExpression", test.expression, test.options, err)
		}
	}
}
