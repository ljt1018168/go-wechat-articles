// Package money 处理人民币金额。
//
// 设计约定：金额一律用 int64 的「分」表示，不用 float64。
// 0.1 + 0.2 != 0.3 这种事在钱上是不能忍的。
package money

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// 哨兵错误。调用方用 errors.Is 判断，不要比字符串。
var (
	ErrEmpty        = errors.New("金额为空")
	ErrFormat       = errors.New("金额格式不对")
	ErrNegative     = errors.New("金额不能为负")
	ErrTooLarge     = errors.New("金额超出上限")
	ErrPercentRange = errors.New("折扣百分比必须在 0~100")
)

// MaxCents 单笔金额上限：10 亿元。
const MaxCents int64 = 100_000_000_000

// ParseAmount 把 "12.34" 这种字符串解析成「分」。
//
// 它是有意不宽容的：小数位超过两位直接报错，不做静默四舍五入。
// 金额上的静默取整，是财务对账时最想打人的那种 bug。
func ParseAmount(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ErrEmpty
	}
	if strings.HasPrefix(s, "-") {
		return 0, fmt.Errorf("%q: %w", s, ErrNegative)
	}

	intPart, fracPart, hasDot := strings.Cut(s, ".")
	if intPart == "" {
		return 0, fmt.Errorf("%q: %w", s, ErrFormat)
	}

	if hasDot {
		switch len(fracPart) {
		case 0:
			return 0, fmt.Errorf("%q: %w", s, ErrFormat)
		case 1:
			fracPart += "0" // "1.5" -> 1 元 50 分
		case 2:
			// 正常
		default:
			return 0, fmt.Errorf("%q: %w", s, ErrFormat)
		}
	}

	yuan, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil || yuan < 0 {
		return 0, fmt.Errorf("%q: %w", s, ErrFormat)
	}

	var cents int64
	if hasDot {
		cents, err = strconv.ParseInt(fracPart, 10, 64)
		if err != nil || cents < 0 {
			return 0, fmt.Errorf("%q: %w", s, ErrFormat)
		}
	}

	if yuan > (MaxCents-cents)/100 {
		return 0, fmt.Errorf("%q: %w", s, ErrTooLarge)
	}
	return yuan*100 + cents, nil
}

// FormatCents 把「分」格式化回 "12.34"。
func FormatCents(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}

// ApplyDiscount 按折扣百分比算出应付金额，四舍五入到分。
//
// 注意：这里算的是「让利 percent%」，percent=20 表示打八折。
func ApplyDiscount(cents int64, percent int) (int64, error) {
	if cents < 0 {
		return 0, fmt.Errorf("cents=%d: %w", cents, ErrNegative)
	}
	if percent < 0 || percent > 100 {
		return 0, fmt.Errorf("percent=%d: %w", percent, ErrPercentRange)
	}
	// +50 是四舍五入的关键：整数除法会向零截断。
	keep := int64(100 - percent)
	return (cents*keep + 50) / 100, nil
}
