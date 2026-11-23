package service

import (
	inventoryV1 "github.com/Mikdad-Force/Ghost/api/gen/go/inventory/service/v1"
)

// stockMoveStateTransition defines the allowed transitions for the stock move
// state machine (a simplified version of Odoo stock.move.state: DRAFT→CONFIRMED→DONE,
// any non-terminal state → CANCELLED; DONE/CANCELLED are terminal).
//
// This is the state machine for planned moves. DRAFT = just created (moves are created as DRAFT when the picking is created);
// CONFIRMED = transitioned by StockPickingService.Confirm (modeled on Odoo action_confirm);
// DONE = transitioned by StockPickingService.Validate within a transaction (create move-line, update
// stock_quant, and write back the purchase received quantity, modeled on Odoo button_validate / _action_done);
// CANCELLED = transitioned by StockPickingService.Cancel (modeled on Odoo action_cancel).
//
// no assigned/partially_available/waiting (reservation layer deferred — the three modules have no outbound sales).
var stockMoveStateTransition = map[inventoryV1.StockMove_State][]inventoryV1.StockMove_State{
	inventoryV1.StockMove_DRAFT: {
		inventoryV1.StockMove_CONFIRMED,
		inventoryV1.StockMove_CANCELLED,
	},
	inventoryV1.StockMove_CONFIRMED: {
		inventoryV1.StockMove_DONE,
		inventoryV1.StockMove_CANCELLED,
	},
}

// validateStockMoveTransition returns true when transitioning from `from` to
// `to` is permitted. Transitions out of terminal states (DONE/CANCELLED) and
// same-state transitions are rejected.
func validateStockMoveTransition(from, to inventoryV1.StockMove_State) bool {
	if from == to {
		return false
	}
	allowed, ok := stockMoveStateTransition[from]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}
