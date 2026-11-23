package service

import (
	purchaseV1 "github.com/Mikdad-Force/Ghost/api/gen/go/purchase/service/v1"
)

// Purchase state machine (pure functions, independent of repositories, easy to unit test).
// Transition diagram:
//
//	DRAFT ──announce──→ ANNOUNCED ──receive──→ RECEIVING ──close──→ COMPLETED
//	  │                     │    ↖ receive ──┘ │
//	  │                     └───cancel────────┤（→ CANCELLED）
//	  ├──cancel──→ CANCELLED                  └───close──→ COMPLETED (allows completing with a short receipt)
//
// COMPLETED / CANCELLED are terminal states; any transition is rejected.

// purchaseCanTransition determine whether a state transition is legal.
func purchaseCanTransition(from, to purchaseV1.PurchaseStatus) bool {
	switch from {
	case purchaseV1.PurchaseStatus_PURCHASE_DRAFT:
		return to == purchaseV1.PurchaseStatus_PURCHASE_ANNOUNCED ||
			to == purchaseV1.PurchaseStatus_PURCHASE_CANCELLED
	case purchaseV1.PurchaseStatus_PURCHASE_ANNOUNCED:
		return to == purchaseV1.PurchaseStatus_PURCHASE_RECEIVING ||
			to == purchaseV1.PurchaseStatus_PURCHASE_COMPLETED ||
			to == purchaseV1.PurchaseStatus_PURCHASE_CANCELLED
	case purchaseV1.PurchaseStatus_PURCHASE_RECEIVING:
		return to == purchaseV1.PurchaseStatus_PURCHASE_COMPLETED ||
			to == purchaseV1.PurchaseStatus_PURCHASE_CANCELLED
	default:
		// COMPLETED / CANCELLED are terminal states
		return false
	}
}

// purchaseActionTarget state action → target state mapping.
func purchaseActionTarget(action string) purchaseV1.PurchaseStatus {
	switch action {
	case "announce":
		return purchaseV1.PurchaseStatus_PURCHASE_ANNOUNCED
	case "cancel":
		return purchaseV1.PurchaseStatus_PURCHASE_CANCELLED
	case "close":
		return purchaseV1.PurchaseStatus_PURCHASE_COMPLETED
	default:
		return purchaseV1.PurchaseStatus_PURCHASE_DRAFT
	}
}

// purchaseReceiveTarget source states allowed for the receive action (receiving is an idempotent, repeatable operation that does not change status
// semantics: ANNOUNCED → RECEIVING is triggered only on first receipt; RECEIVING stays unchanged).
func purchaseReceiveAllowed(from purchaseV1.PurchaseStatus) bool {
	return from == purchaseV1.PurchaseStatus_PURCHASE_ANNOUNCED ||
		from == purchaseV1.PurchaseStatus_PURCHASE_RECEIVING
}

// purchaseLineFacts snapshot of line quantity facts (pure data, free of proto/ent dependencies, easy to unit test).
type purchaseLineFacts struct {
	ID          uint32
	ExpectedQty int64
	ReceivedQty int64
	PutawayQty  int64
	QcStatus    purchaseV1.PurchaseQcStatus
}

// validateReceiveQuantities check for over-receipt (pure function).
// for each line: the quantity must be positive; cumulative received + this quantity ≤ expected.
// return the IDs of violating lines; an empty slice means all passed.
func validateReceiveQuantities(lines []purchaseLineFacts, reqLines map[uint32]int64) []uint32 {
	var violated []uint32
	for _, line := range lines {
		delta, ok := reqLines[line.ID]
		if !ok || delta == 0 {
			continue
		}
		if delta < 0 {
			violated = append(violated, line.ID)
			continue
		}
		if line.ReceivedQty+delta > line.ExpectedQty {
			violated = append(violated, line.ID)
		}
	}
	return violated
}

// validatePutawayQuantities check for over-putaway (pure function).
// for each line: the quantity must be positive; QC must pass; cumulative put away + this quantity ≤ cumulative received.
func validatePutawayQuantities(lines []purchaseLineFacts, reqLines map[uint32]int64) []uint32 {
	var violated []uint32
	for _, line := range lines {
		delta, ok := reqLines[line.ID]
		if !ok || delta == 0 {
			continue
		}
		if delta < 0 {
			violated = append(violated, line.ID)
			continue
		}
		if line.QcStatus != purchaseV1.PurchaseQcStatus_QC_PASS {
			violated = append(violated, line.ID)
			continue
		}
		if line.PutawayQty+delta > line.ReceivedQty {
			violated = append(violated, line.ID)
		}
	}
	return violated
}
