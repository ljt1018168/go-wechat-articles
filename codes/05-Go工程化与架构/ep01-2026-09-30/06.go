// Package order 是订单域，依赖 money 包做金额解析。
package order

import (
	"errors"
	"fmt"

	"github.com/taoge/gotest-demo/money"
)

// ErrBadQty 数量不合法。
var ErrBadQty = errors.New("数量必须为正整数")

// Line 是订单里的一行。
type Line struct {
	SKU       string
	PriceText string // 价格原文，来自上游 JSON（所以是字符串）
	Qty       int
}

// Order 是一笔订单。
type Order struct {
	Lines []Line
}

// TotalCents 汇总订单金额（分）。
func (o Order) TotalCents() (int64, error) {
	var sum int64
	for i, l := range o.Lines {
		if l.Qty <= 0 {
			return 0, fmt.Errorf("第 %d 行 %s: %w", i, l.SKU, ErrBadQty)
		}
		p, err := money.ParseAmount(l.PriceText)
		if err != nil {
			return 0, fmt.Errorf("第 %d 行 %s: %w", i, l.SKU, err)
		}
		if sum > money.MaxCents-p*int64(l.Qty) {
			return 0, fmt.Errorf("订单总额超过上限 %s", money.FormatCents(money.MaxCents))
		}
		sum += p * int64(l.Qty)
	}
	return sum, nil
}

// TotalWithDiscount 汇总后再按折扣计算应付金额。
func (o Order) TotalWithDiscount(percent int) (int64, error) {
	total, err := o.TotalCents()
	if err != nil {
		return 0, err
	}
	return money.ApplyDiscount(total, percent)
}
