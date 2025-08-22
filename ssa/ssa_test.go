package ssa

import (
	"strings"
	"testing"
)

func TestSSAConversion(t *testing.T) {
	// Build a CFG for code like:
	// x = 1
	// y = 1
	// if (cond) {
	//   y = 2
	// }
	// z = x + y

	cfg := NewCFG()
	b0 := cfg.AddBlock() // Entry
	b1 := cfg.AddBlock() // if-true
	b2 := cfg.AddBlock() // merge

	// B0: Entry
	b0.Instructions = append(b0.Instructions, &Instruction{Op: "assign", Dest: "x", Args: []string{"1"}})
	b0.Instructions = append(b0.Instructions, &Instruction{Op: "assign", Dest: "y", Args: []string{"1"}})
	cfg.AddEdge(b0, b1)
	cfg.AddEdge(b0, b2) // Assume a conditional branch

	// B1: if-true
	b1.Instructions = append(b1.Instructions, &Instruction{Op: "assign", Dest: "y", Args: []string{"2"}})
	cfg.AddEdge(b1, b2)

	// B2: Merge
	b2.Instructions = append(b2.Instructions, &Instruction{Op: "add", Dest: "z", Args: []string{"x", "y"}})

	// Manually set dominators for this test case
	b1.DominatedBy = b0
	b2.DominatedBy = b0
	
	// Convert to SSA
	cfg.ToSSA()

	// Verification
	// Check for phi function in B2 for variable 'y'
	foundPhi := false
	for _, inst := range b2.Instructions {
		if inst.IsPhi && strings.HasPrefix(inst.Dest, "y_") {
			foundPhi = true
			if len(inst.Args) != 2 {
				t.Errorf("Expected 2 arguments for phi function, got %d", len(inst.Args))
			}
			// Check if phi args are renamed
			if !strings.HasPrefix(inst.Args[0], "y_") || !strings.HasPrefix(inst.Args[1], "y_") {
				t.Errorf("Phi arguments are not renamed: %v", inst.Args)
			}
			break
		}
	}

	if !foundPhi {
		t.Error("Expected a phi function for 'y' in the merge block B2")
	}

	// Check for renamed 'z'
	zInst := b2.Instructions[len(b2.Instructions)-1]
	if !strings.HasPrefix(zInst.Dest, "z_") {
		t.Errorf("Variable 'z' was not renamed. Got: %s", zInst.Dest)
	}

	t.Log("\n" + cfg.String())
}