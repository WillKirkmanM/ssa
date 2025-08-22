package main

import (
	"fmt"

	"github.com/WillKirkmanM/ssa/ssa" 
)

func main() {
	fmt.Println("Building a Control-Flow Graph for a conditional assignment...")

	// This example simulates the CFG for Go code like:
	// func example(cond bool) {
	//     var x int = 10
	//     if cond {
	//         x = 20
	//     }
	//     // after if
	//     y := x
	// }

	cfg := ssa.NewCFG()

	// Block 0: Entry point, initial assignment
	b0 := cfg.AddBlock()
	b0.Instructions = append(b0.Instructions, &ssa.Instruction{Op: "assign", Dest: "x", Args: []string{"10"}})
	
	// Block 1: The 'if' block
	b1 := cfg.AddBlock()
	b1.Instructions = append(b1.Instructions, &ssa.Instruction{Op: "assign", Dest: "x", Args: []string{"20"}})

	// Block 2: The merge block after the 'if'
	b2 := cfg.AddBlock()
	b2.Instructions = append(b2.Instructions, &ssa.Instruction{Op: "mov", Dest: "y", Args: []string{"x"}})

	// Connect the blocks to form the CFG
	cfg.AddEdge(b0, b1) // If condition is true
	cfg.AddEdge(b0, b2) // If condition is false
	cfg.AddEdge(b1, b2) // After 'if' block, go to merge

	// Manually set dominators
	b1.DominatedBy = b0
	b2.DominatedBy = b0
	
	fmt.Println("\n--- Original CFG ---")
	fmt.Println(cfg.String())

	// Convert the CFG to SSA form
	cfg.ToSSA()
	
	fmt.Println("\n--- CFG in SSA Form ---")
	fmt.Println(cfg.String())
}