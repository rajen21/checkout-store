package main

import (
	"fmt"
	"testing"
)

func TestCheckout(t *testing.T) {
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

	t.Run("3 Apple TVs and 1 VGA adapter", func(t *testing.T) {
		co := NewCheckout(pricingRules, catalog)
		co.Scan("atv")
		co.Scan("atv")
		co.Scan("atv")
		co.Scan("vga")

		expected := 249.00
		result := co.Total()

		if fmt.Sprintf("%.2f", result) != fmt.Sprintf("%.2f", expected) {
			t.Errorf("Expected %.2f but got %.2f", expected, result)
		}
	})

	t.Run("2 Apple TVs and 5 iPads", func(t *testing.T) {
		co := NewCheckout(pricingRules, catalog)
		co.Scan("atv")
		co.Scan("ipd")
		co.Scan("ipd")
		co.Scan("atv")
		co.Scan("ipd")
		co.Scan("ipd")
		co.Scan("ipd")

		expected := 2718.95
		result := co.Total()

		if fmt.Sprintf("%.2f", result) != fmt.Sprintf("%.2f", expected) {
			t.Errorf("Expected %.2f but got %.2f", expected, result)
		}
	})

	t.Run("Empty checkout", func(t *testing.T) {
		co := NewCheckout(pricingRules, catalog)

		expected := 0.00
		result := co.Total()

		if result != expected {
			t.Errorf("Expected %.2f but got %.2f", expected, result)
		}
	})

	t.Run("Single MacBook Pro", func(t *testing.T) {
		co := NewCheckout(pricingRules, catalog)
		co.Scan("mbp")

		expected := 1399.99
		result := co.Total()

		if fmt.Sprintf("%.2f", result) != fmt.Sprintf("%.2f", expected) {
			t.Errorf("Expected %.2f but got %.2f", expected, result)
		}
	})

	t.Run("4 iPads - no bulk discount", func(t *testing.T) {
		co := NewCheckout(pricingRules, catalog)
		co.Scan("ipd")
		co.Scan("ipd")
		co.Scan("ipd")
		co.Scan("ipd")

		expected := 549.99 * 4
		result := co.Total()

		if fmt.Sprintf("%.2f", result) != fmt.Sprintf("%.2f", expected) {
			t.Errorf("Expected %.2f but got %.2f", expected, result)
		}
	})

	t.Run("6 Apple TVs - 3 for 2 deal twice", func(t *testing.T) {
		co := NewCheckout(pricingRules, catalog)
		co.Scan("atv")
		co.Scan("atv")
		co.Scan("atv")
		co.Scan("atv")
		co.Scan("atv")
		co.Scan("atv")

		expected := 109.50 * 4
		result := co.Total()

		if fmt.Sprintf("%.2f", result) != fmt.Sprintf("%.2f", expected) {
			t.Errorf("Expected %.2f but got %.2f", expected, result)
		}
	})
}
