package service

import (
	"testing"

	purchaseV1 "github.com/Mikdad-Force/Ghost/api/gen/go/purchase/service/v1"
)

func TestPurchaseCanTransition(t *testing.T) {
	cases := []struct {
		name string
		from purchaseV1.PurchaseStatus
		to   purchaseV1.PurchaseStatus
		want bool
	}{
		{"draft→announced", purchaseV1.PurchaseStatus_PURCHASE_DRAFT, purchaseV1.PurchaseStatus_PURCHASE_ANNOUNCED, true},
		{"draft→cancelled", purchaseV1.PurchaseStatus_PURCHASE_DRAFT, purchaseV1.PurchaseStatus_PURCHASE_CANCELLED, true},
		{"draft→receiving (invalid state jump)", purchaseV1.PurchaseStatus_PURCHASE_DRAFT, purchaseV1.PurchaseStatus_PURCHASE_RECEIVING, false},
		{"draft→completed (invalid state jump)", purchaseV1.PurchaseStatus_PURCHASE_DRAFT, purchaseV1.PurchaseStatus_PURCHASE_COMPLETED, false},
		{"announced→receiving", purchaseV1.PurchaseStatus_PURCHASE_ANNOUNCED, purchaseV1.PurchaseStatus_PURCHASE_RECEIVING, true},
		{"announced→completed (short receipt close)", purchaseV1.PurchaseStatus_PURCHASE_ANNOUNCED, purchaseV1.PurchaseStatus_PURCHASE_COMPLETED, true},
		{"announced→cancelled", purchaseV1.PurchaseStatus_PURCHASE_ANNOUNCED, purchaseV1.PurchaseStatus_PURCHASE_CANCELLED, true},
		{"receiving→completed", purchaseV1.PurchaseStatus_PURCHASE_RECEIVING, purchaseV1.PurchaseStatus_PURCHASE_COMPLETED, true},
		{"receiving→cancelled", purchaseV1.PurchaseStatus_PURCHASE_RECEIVING, purchaseV1.PurchaseStatus_PURCHASE_CANCELLED, true},
		{"receiving→announced (rollback not allowed)", purchaseV1.PurchaseStatus_PURCHASE_RECEIVING, purchaseV1.PurchaseStatus_PURCHASE_ANNOUNCED, false},
		{"completed→any (terminal state)", purchaseV1.PurchaseStatus_PURCHASE_COMPLETED, purchaseV1.PurchaseStatus_PURCHASE_ANNOUNCED, false},
		{"cancelled→any (terminal state)", purchaseV1.PurchaseStatus_PURCHASE_CANCELLED, purchaseV1.PurchaseStatus_PURCHASE_DRAFT, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := purchaseCanTransition(tc.from, tc.to); got != tc.want {
				t.Fatalf("purchaseCanTransition(%s → %s) = %v, want %v", tc.from, tc.to, got, tc.want)
			}
		})
	}
}

func TestPurchaseReceiveAllowed(t *testing.T) {
	for _, s := range []purchaseV1.PurchaseStatus{purchaseV1.PurchaseStatus_PURCHASE_ANNOUNCED, purchaseV1.PurchaseStatus_PURCHASE_RECEIVING} {
		if !purchaseReceiveAllowed(s) {
			t.Fatalf("purchaseReceiveAllowed(%s) = false, want true", s)
		}
	}
	for _, s := range []purchaseV1.PurchaseStatus{purchaseV1.PurchaseStatus_PURCHASE_DRAFT, purchaseV1.PurchaseStatus_PURCHASE_COMPLETED, purchaseV1.PurchaseStatus_PURCHASE_CANCELLED} {
		if purchaseReceiveAllowed(s) {
			t.Fatalf("purchaseReceiveAllowed(%s) = true, want false", s)
		}
	}
}

func TestValidateReceiveQuantities(t *testing.T) {
	lines := []purchaseLineFacts{
		{ID: 1, ExpectedQty: 100, ReceivedQty: 0},
		{ID: 2, ExpectedQty: 50, ReceivedQty: 40},
		{ID: 3, ExpectedQty: 10, ReceivedQty: 10},
	}

	// normal: line 1 fully received + line 2 receives the remainder
	if got := validateReceiveQuantities(lines, map[uint32]int64{1: 100, 2: 10}); len(got) != 0 {
		t.Fatalf("valid receive flagged lines %v", got)
	}

	// over-receipt: line 1 receives 101 > 100
	got := validateReceiveQuantities(lines, map[uint32]int64{1: 101})
	if len(got) != 1 || got[0] != 1 {
		t.Fatalf("over-receipt on line 1: got %v, want [1]", got)
	}

	// over-receipt: line 2 already received 40, receive 11 more (40+11>50)
	got = validateReceiveQuantities(lines, map[uint32]int64{2: 11})
	if len(got) != 1 || got[0] != 2 {
		t.Fatalf("cumulative over-receipt on line 2: got %v, want [2]", got)
	}

	// receiving again on a fully received line (idempotent repeat-submit guard)
	got = validateReceiveQuantities(lines, map[uint32]int64{3: 1})
	if len(got) != 1 || got[0] != 3 {
		t.Fatalf("re-receive on full line 3: got %v, want [3]", got)
	}

	// negative quantity
	got = validateReceiveQuantities(lines, map[uint32]int64{1: -5})
	if len(got) != 1 || got[0] != 1 {
		t.Fatalf("negative qty on line 1: got %v, want [1]", got)
	}
}

func TestValidatePutawayQuantities(t *testing.T) {
	lines := []purchaseLineFacts{
		{ID: 1, ExpectedQty: 100, ReceivedQty: 80, PutawayQty: 0, QcStatus: purchaseV1.PurchaseQcStatus_QC_PASS},
		{ID: 2, ExpectedQty: 50, ReceivedQty: 30, PutawayQty: 10, QcStatus: purchaseV1.PurchaseQcStatus_QC_PASS},
		{ID: 3, ExpectedQty: 10, ReceivedQty: 10, PutawayQty: 0, QcStatus: purchaseV1.PurchaseQcStatus_QC_FAIL},
		{ID: 4, ExpectedQty: 10, ReceivedQty: 10, PutawayQty: 0, QcStatus: purchaseV1.PurchaseQcStatus_QC_PENDING},
	}

	// normal: line 1 put away 80 (≤ received)
	if got := validatePutawayQuantities(lines, map[uint32]int64{1: 80}); len(got) != 0 {
		t.Fatalf("valid putaway flagged lines %v", got)
	}

	// Remaining-quantity case: line 2 already put away 10, put away 21 more (10+21>30 received)
	got := validatePutawayQuantities(lines, map[uint32]int64{2: 21})
	if len(got) != 1 || got[0] != 2 {
		t.Fatalf("putaway exceeds received on line 2: got %v, want [2]", got)
	}

	// QC gate: QC_FAIL cannot be put away
	got = validatePutawayQuantities(lines, map[uint32]int64{3: 1})
	if len(got) != 1 || got[0] != 3 {
		t.Fatalf("qc-fail line 3 putaway: got %v, want [3]", got)
	}

	// QC gate: QC_PENDING cannot be put away
	got = validatePutawayQuantities(lines, map[uint32]int64{4: 1})
	if len(got) != 1 || got[0] != 4 {
		t.Fatalf("qc-pending line 4 putaway: got %v, want [4]", got)
	}

	// over-putaway: line 1 put away 81 > received 80
	got = validatePutawayQuantities(lines, map[uint32]int64{1: 81})
	if len(got) != 1 || got[0] != 1 {
		t.Fatalf("over-putaway on line 1: got %v, want [1]", got)
	}
}

func TestPurchaseActionTarget(t *testing.T) {
	if purchaseActionTarget("announce") != purchaseV1.PurchaseStatus_PURCHASE_ANNOUNCED {
		t.Fatal("announce target mismatch")
	}
	if purchaseActionTarget("cancel") != purchaseV1.PurchaseStatus_PURCHASE_CANCELLED {
		t.Fatal("cancel target mismatch")
	}
	if purchaseActionTarget("close") != purchaseV1.PurchaseStatus_PURCHASE_COMPLETED {
		t.Fatal("close target mismatch")
	}
}
