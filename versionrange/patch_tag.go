package versionrange

import "strings"

// patchStyle 决定两段主版本后的 pN 按紧贴补丁还是独立后缀处理。
// 同一范围复用同一顺序，不能根据每次比较的两个操作数临时切换，否则会破坏传递性。
type patchStyle uint8

const (
	// patchCompact 采用 10.6p2 的补丁语义，供普通版本直接比较和含此类边界的范围使用。
	patchCompact patchStyle = iota
	// patchSeparated 沿用 V_10_6_P2 作为独立后缀时与裸版本的历史顺序。
	patchSeparated
	// patchUnchanged 无明确补丁边界时不改变原有排序。
	patchUnchanged
)

// ForRange 返回绑定到 begin 和 end 的只读比较器，空字符串表示对应边界无界。
// 调用前须已成功创建比较器。此方法只选择排序规则，不校验边界，错误由 Compare 或 ValidateRange 返回。
// normal 范围优先采用紧贴的 pN 边界，其次采用分隔标签。其他范围和版本策略保持原有行为。
func (c *Comparator) ForRange(begin, end string) *Comparator {
	if c == nil || c.classification.VersionScheme != SchemeNormal {
		return c
	}
	scoped := *c
	scoped.patch = patchUnchanged
	style := patchUnchanged
	for _, bound := range []string{begin, end} {
		if bound == "" {
			continue
		}
		value, err := scoped.normalize(bound)
		if err != nil {
			continue
		}
		_, _, current := splitPatchTag(value)
		// 紧贴补丁的优先级最高，检查另一端时仍需读取未经转换的原始写法。
		if current == patchCompact {
			style = current
			break
		}
		if current == patchSeparated {
			style = current
		}
	}
	scoped.patch = style
	return &scoped
}

// splitPatchTag 只接受完整的两段数字主版本、可选的点或下划线以及 p 加数字。
// 外层已处理普通 v 前缀，V_ 需要单独处理。三段版本、-pN、路径和附加构建信息保持原状。
func splitPatchTag(value string) (main, number string, style patchStyle) {
	if strings.HasPrefix(value, "V_") || strings.HasPrefix(value, "v_") {
		value = value[2:]
	}
	i := len(value)
	for i > 0 && value[i-1] >= '0' && value[i-1] <= '9' {
		i--
	}
	if i == len(value) || i < 4 || (value[i-1] != 'p' && value[i-1] != 'P') {
		return "", "", patchUnchanged
	}
	number = value[i:]
	main = value[:i-1]
	style = patchCompact
	if last := main[len(main)-1]; last == '_' || last == '.' {
		style = patchSeparated
		main = main[:len(main)-1]
	}
	sep := strings.IndexAny(main, "._")
	if sep <= 0 || sep == len(main)-1 {
		return "", "", patchUnchanged
	}
	for j := 0; j < len(main); j++ {
		if j != sep && (main[j] < '0' || main[j] > '9') {
			return "", "", patchUnchanged
		}
	}
	return main, number, style
}

// normalizePatchTag 只在原始标签与目标写法不同的情况下分配字符串，保留补丁号的数值顺序。
func (style patchStyle) normalizePatchTag(value string) string {
	if style == patchUnchanged {
		return value
	}
	main, number, original := splitPatchTag(value)
	if original == patchUnchanged || original == style {
		return value
	}
	if style == patchSeparated {
		return main + ".p" + number
	}
	return main + "p" + number
}
