package ssa

import (
	"fmt"
	"strings"
)

// Instruction represents an instruction in the IR.
type Instruction struct {
	Op    string   // The operation, e.g., "add", "assign"
	Dest  string   // Destination variable
	Args  []string // Source variables / arguments
	IsPhi bool     // Flag to indicate if it's a phi function
}

// BasicBlock represents a node in the Control-Flow Graph (CFG).
type BasicBlock struct {
	ID           int
	Instructions []*Instruction
	Predecessors []*BasicBlock
	Successors   []*BasicBlock
	DominatedBy  *BasicBlock // Immediate dominator
	DomFrontier  []*BasicBlock // Dominance Frontier
}

// CFG represents the Control-Flow Graph.
type CFG struct {
	Blocks []*BasicBlock
	Entry  *BasicBlock
}

// NewCFG creates an empty CFG.
func NewCFG() *CFG {
	return &CFG{}
}

// AddBlock adds a new basic block to the CFG.
func (g *CFG) AddBlock() *BasicBlock {
	block := &BasicBlock{ID: len(g.Blocks)}
	g.Blocks = append(g.Blocks, block)
	if g.Entry == nil {
		g.Entry = block
	}
	return block
}

// AddEdge connects two basic blocks.
func (g *CFG) AddEdge(from, to *BasicBlock) {
	from.Successors = append(from.Successors, to)
	to.Predecessors = append(to.Predecessors, from)
}

// String provides a human-readable representation of the CFG.
func (g *CFG) String() string {
	var sb strings.Builder
	for _, block := range g.Blocks {
		sb.WriteString(fmt.Sprintf("Block %d:\n", block.ID))
		if len(block.Predecessors) > 0 {
			preds := []string{}
			for _, p := range block.Predecessors {
				preds = append(preds, fmt.Sprintf("B%d", p.ID))
			}
			sb.WriteString(fmt.Sprintf("  Preds: %s\n", strings.Join(preds, ", ")))
		}
		for _, inst := range block.Instructions {
			if inst.IsPhi {
				sb.WriteString(fmt.Sprintf("  %s = phi(%s)\n", inst.Dest, strings.Join(inst.Args, ", ")))
			} else {
				sb.WriteString(fmt.Sprintf("  %s = %s %s\n", inst.Dest, inst.Op, strings.Join(inst.Args, ", ")))
			}
		}
		if len(block.Successors) > 0 {
			succs := []string{}
			for _, s := range block.Successors {
				succs = append(succs, fmt.Sprintf("B%d", s.ID))
			}
			sb.WriteString(fmt.Sprintf("  Succs: %s\n", strings.Join(succs, ", ")))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// computeDominators calculates the immediate dominators for each block.
func (g *CFG) computeDominators() {
	if g.Entry == nil {
		return
	}

	for _, b := range g.Blocks {
		if len(b.Predecessors) == 1 {
			b.DominatedBy = b.Predecessors[0]
		}
	}
	g.Entry.DominatedBy = nil // Entry block has no dominator
}

// computeDominanceFrontier calculates the dominance frontier for each block.
func (g *CFG) computeDominanceFrontier() {
	g.computeDominators() // First, we need dominators
	for _, b := range g.Blocks {
		if len(b.Predecessors) >= 2 {
			for _, p := range b.Predecessors {
				runner := p
				for runner != nil && runner.DominatedBy != b.DominatedBy {
					// Add 'b' to the dominance frontier of 'runner'
					runner.DomFrontier = append(runner.DomFrontier, b)
					runner = runner.DominatedBy
				}
			}
		}
	}
}

// InsertPhiFunctions places phi functions where they are needed.
func (g *CFG) InsertPhiFunctions() {
	g.computeDominanceFrontier()

	globals := make(map[string]struct{}) // All variables defined in the function
	defSites := make(map[string]map[*BasicBlock]struct{}) // Where each variable is defined

	// Find all variable definitions
	for _, block := range g.Blocks {
		for _, inst := range block.Instructions {
			if inst.Dest != "" && !inst.IsPhi {
				globals[inst.Dest] = struct{}{}
				if _, ok := defSites[inst.Dest]; !ok {
					defSites[inst.Dest] = make(map[*BasicBlock]struct{})
				}
				defSites[inst.Dest][block] = struct{}{}
			}
		}
	}

	// Insert phi functions using dominance frontiers
	for v := range globals {
		worklist := make([]*BasicBlock, 0, len(defSites[v]))
		for b := range defSites[v] {
			worklist = append(worklist, b)
		}

		for len(worklist) > 0 {
			curr := worklist[0]
			worklist = worklist[1:]

			for _, df := range curr.DomFrontier {
				// Check if a phi function for 'v' is already here
				hasPhi := false
				for _, inst := range df.Instructions {
					if inst.IsPhi && inst.Dest == v {
						hasPhi = true
						break
					}
				}

				if !hasPhi {
					// Insert a phi function
					numArgs := len(df.Predecessors)
					phi := &Instruction{
						Op:    "phi",
						Dest:  v,
						Args:  make([]string, numArgs),
						IsPhi: true,
					}
					// Prepend phi function to keep it at the top
					df.Instructions = append([]*Instruction{phi}, df.Instructions...)

					// This block now defines 'v', so add it to the worklist
					worklist = append(worklist, df)
				}
			}
		}
	}
}

// renameVariables performs the variable renaming step of SSA construction.
func (g *CFG) renameVariables() {
	count := make(map[string]int)
	stacks := make(map[string][]int)

	var rename func(b *BasicBlock)
	rename = func(b *BasicBlock) {
		// 1. Rename phi functions destinations
		for _, inst := range b.Instructions {
			if inst.IsPhi {
				newName, c, s := newName(inst.Dest, count, stacks)
				inst.Dest = newName
				count = c
				stacks = s
			}
		}

		// 2. Rename instruction destinations
		for _, inst := range b.Instructions {
			if !inst.IsPhi && inst.Dest != "" {
				newName, c, s := newName(inst.Dest, count, stacks)
				inst.Dest = newName
				count = c
				stacks = s
			}
		}
		
		// 3. Rename instruction arguments (uses)
		for _, inst := range b.Instructions {
			if !inst.IsPhi {
				for i, arg := range inst.Args {
					if stack, ok := stacks[arg]; ok && len(stack) > 0 {
						inst.Args[i] = fmt.Sprintf("%s_%d", arg, stack[len(stack)-1])
					}
				}
			}
		}

		// 4. Update phi function arguments in successors
		for _, s := range b.Successors {
			for _, inst := range s.Instructions {
				if inst.IsPhi {
					predIndex := -1
					for i, p := range s.Predecessors {
						if p == b {
							predIndex = i
							break
						}
					}
					if predIndex != -1 {
						originalVar := strings.Split(inst.Dest, "_")[0]
						if stack, ok := stacks[originalVar]; ok && len(stack) > 0 {
							inst.Args[predIndex] = fmt.Sprintf("%s_%d", originalVar, stack[len(stack)-1])
						}
					}
				}
			}
		}
		
		// 5. Recurse on children in the dominator tree
		for _, child := range g.Blocks {
			if child.DominatedBy == b {
				rename(child)
			}
		}
		
		// 6. Pop names from stacks
		for _, inst := range b.Instructions {
			if inst.Dest != "" {
				originalVar := strings.Split(inst.Dest, "_")[0]
				if stack, ok := stacks[originalVar]; ok && len(stack) > 0 {
					stacks[originalVar] = stack[:len(stack)-1]
				}
			}
		}
	}

	rename(g.Entry)
}

// newName generates a new subscripted name for a variable and pushes it onto the stack.
func newName(v string, count map[string]int, stacks map[string][]int) (string, map[string]int, map[string][]int) {
	i := count[v]
	count[v] = i + 1
	stacks[v] = append(stacks[v], i)
	return fmt.Sprintf("%s_%d", v, i), count, stacks
}

// ToSSA converts the entire CFG to Static Single Assignment form.
func (g *CFG) ToSSA() {
	g.InsertPhiFunctions()
	g.renameVariables()
}