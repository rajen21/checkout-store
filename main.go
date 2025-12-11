package main

import (
	"fmt"
)

type Item struct {
	SKU   string
	Name  string
	Price float64
}

type StandardPricing struct{}

type PricingRule interface {
	Apply(items []Item) float64
}

func (s StandardPricing) Apply(items []Item) float64 {
	total := 0.0
	for _, it := range items {
		total += it.Price
	}
	return total
}

type BuyXGetYFree struct {
	SKU       string
	BuyCount  int
	FreeCount int
}

func (b BuyXGetYFree) Apply(items []Item) float64 {
	count := 0
	price := 0.0
	for _, it := range items {
		if it.SKU == b.SKU {
			count++
			price = it.Price
		}
	}
	if count == 0 {
		return 0.0
	}
	setCount := count / (b.BuyCount + b.FreeCount)
	rem := count % (b.BuyCount + b.FreeCount)
	chargebles := setCount*b.BuyCount + rem
	return float64(chargebles) * price
}

type BulkDiscount struct {
	SKU             string
	MinQuantity     int
	DiscountedPrice float64
}

func (b BulkDiscount) Apply(items []Item) float64 {
	count := 0
	price := 0.0
	for _, it := range items {
		if it.SKU == b.SKU {
			count++
			price = it.Price
		}
	}
	if count == 0 {
		return 0.0
	}
	if count > b.MinQuantity {
		return float64(count) * b.DiscountedPrice
	}
	return float64(count) * price
}

type Checkout struct {
	pricingRules []PricingRule
	items        []Item
	catalog      map[string]Item
}

func NewCheckout(pricingRules []PricingRule, catalog map[string]Item) *Checkout {
	return &Checkout{
		pricingRules: pricingRules,
		items:        []Item{},
		catalog:      catalog,
	}
}

func (c *Checkout) Scan(sku string) {
	if item, exists := c.catalog[sku]; exists {
		c.items = append(c.items, item)
	}
}

func (c *Checkout) Total() float64 {
	if len(c.items) == 0 {
		return 0.0
	}

	itemsBySKU := make(map[string][]Item)
	for _, item := range c.items {
		itemsBySKU[item.SKU] = append(itemsBySKU[item.SKU], item)
	}

	total := 0.0
	processedSKUs := make(map[string]bool)

	for _, rule := range c.pricingRules {
		switch r := rule.(type) {
		case BuyXGetYFree:
			if !processedSKUs[r.SKU] {
				total += r.Apply(c.items)
				processedSKUs[r.SKU] = true
			}
		case BulkDiscount:
			if !processedSKUs[r.SKU] {
				total += r.Apply(c.items)
				processedSKUs[r.SKU] = true
			}
		}
	}
	for sku, items := range itemsBySKU {
		if !processedSKUs[sku] {
			for _, item := range items {
				total += item.Price
			}
		}
	}

	return total
}

func main() {
	catalog := map[string]Item{
		"ipd": {SKU: "ipd", Name: "Super iPad", Price: 549.99},
		"mbp": {SKU: "mbp", Name: "MacBook Pro", Price: 1399.99},
		"atv": {SKU: "atv", Name: "Apple TV", Price: 109.50},
		"vga": {SKU: "vga", Name: "VGA adapter", Price: 30.00},
	}
	pricingRules := []PricingRule{
		BuyXGetYFree{SKU: "atv", BuyCount: 2, FreeCount: 1},
		BulkDiscount{SKU: "ipd", MinQuantity: 4, DiscountedPrice: 499.99},
	}
	co := NewCheckout(pricingRules, catalog)
	co.Scan("atv")
	co.Scan("atv")
	co.Scan("atv")
	co.Scan("vga")
	fmt.Printf("Total: $%.2f\n", co.Total())

	co2 := NewCheckout(pricingRules, catalog)
	co2.Scan("atv")
	co2.Scan("ipd")
	co2.Scan("ipd")
	co2.Scan("atv")
	co2.Scan("ipd")
	co2.Scan("ipd")
	co2.Scan("ipd")
	fmt.Printf("Total: $%.2f\n", co2.Total())
}
