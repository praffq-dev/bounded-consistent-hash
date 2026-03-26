package main

import (
	"fmt"
	"testing"
)

// --------------------------------------------------------------------------
// TEST 1: Basic walkthrough
// --------------------------------------------------------------------------
func TestBasicAssignment(t *testing.T) {
	ring := NewHashRing(0.25, 20)

	ring.AddNode("A")
	ring.AddNode("B")
	ring.AddNode("C")

	fmt.Println("=== Assigning 6 balls to 3 nodes (ε=0.25) ===")
	fmt.Printf("Max load per node: %d\n\n", ring.MaxLoad())

	for i := 1; i <= 6; i++ {
		key := fmt.Sprintf("ball-%d", i)
		node, err := ring.AssignNode(key)
		if err != nil {
			t.Fatalf("failed to assign %s: %v", key, err)
		}
		fmt.Printf("  %s → node %s  (loads: %v, capacity: %d)\n",
			key, node, ring.GetLoads(), ring.MaxLoad())
	}

	loads := ring.GetLoads()
	maxL := ring.MaxLoad()
	for node, load := range loads {
		if load > maxL {
			t.Errorf("node %s has load %d, exceeds max %d", node, load, maxL)
		}
	}
	fmt.Printf("\nFinal loads: %v (max allowed: %d)\n", loads, maxL)
}

// --------------------------------------------------------------------------
// TEST 2: Bounded load guarantee — the key property
// --------------------------------------------------------------------------
func TestBoundedLoadGuarantee(t *testing.T) {
	ring := NewHashRing(0.5, 150)

	for i := 0; i < 5; i++ {
		ring.AddNode(fmt.Sprintf("server-%d", i))
	}

	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("request-%d", i)
		_, err := ring.AssignNode(key)
		if err != nil {
			t.Fatalf("assignment failed: %v", err)
		}
	}

	loads := ring.GetLoads()
	maxL := ring.MaxLoad()
	avg := float64(ring.TotalLoad()) / float64(ring.NodeCount())

	fmt.Println("\n=== Bounded Load Guarantee (1000 balls, 5 nodes, ε=0.5) ===")
	fmt.Printf("Average load: %.1f\n", avg)
	fmt.Printf("Max allowed per node: %d (avg × 1.5 = %.1f)\n", maxL, avg*1.5)
	fmt.Println("Actual loads:")

	for node, load := range loads {
		bar := ""
		for j := 0; j < load/5; j++ {
			bar += "█"
		}
		status := "OK"
		if load > maxL {
			status = "OVER!"
			t.Errorf("node %s exceeds max load: %d > %d", node, load, maxL)
		}
		fmt.Printf("  %-12s %4d %s  %s\n", node, load, bar, status)
	}
}

// --------------------------------------------------------------------------
// TEST 3: Compare bounded vs unbounded (regular consistent hashing)
// --------------------------------------------------------------------------
func TestCompareWithUnbounded(t *testing.T) {
	fmt.Println("\n=== Comparing Bounded vs Unbounded ===")

	// Unbounded: huge epsilon = effectively regular consistent hashing
	unbounded := NewHashRing(1000.0, 150)
	for i := 0; i < 5; i++ {
		unbounded.AddNode(fmt.Sprintf("server-%d", i))
	}
	for i := 0; i < 1000; i++ {
		unbounded.AssignNode(fmt.Sprintf("req-%d", i))
	}

	fmt.Println("\nUnbounded (regular consistent hashing):")
	uLoads := unbounded.GetLoads()
	uMin, uMax := 1000, 0
	for node, load := range uLoads {
		if load < uMin {
			uMin = load
		}
		if load > uMax {
			uMax = load
		}
		fmt.Printf("  %-12s %4d\n", node, load)
	}
	fmt.Printf("  Spread: min=%d, max=%d, ratio=%.2fx\n", uMin, uMax, float64(uMax)/float64(uMin))

	// Bounded: ε=0.25
	bounded := NewHashRing(0.25, 150)
	for i := 0; i < 5; i++ {
		bounded.AddNode(fmt.Sprintf("server-%d", i))
	}
	for i := 0; i < 1000; i++ {
		bounded.AssignNode(fmt.Sprintf("req-%d", i))
	}

	fmt.Println("\nBounded (ε=0.25):")
	bLoads := bounded.GetLoads()
	bMin, bMax := 1000, 0
	for node, load := range bLoads {
		if load < bMin {
			bMin = load
		}
		if load > bMax {
			bMax = load
		}
		fmt.Printf("  %-12s %4d\n", node, load)
	}
	fmt.Printf("  Spread: min=%d, max=%d, ratio=%.2fx\n", bMin, bMax, float64(bMax)/float64(bMin))
	fmt.Printf("  Max allowed: %d\n", bounded.MaxLoad())
}

// --------------------------------------------------------------------------
// TEST 4: Adding a node — observe redistribution
// --------------------------------------------------------------------------
func TestAddNode(t *testing.T) {
	fmt.Println("\n=== Adding a Node Mid-Flight ===")

	ring := NewHashRing(0.25, 150)
	for i := 0; i < 3; i++ {
		ring.AddNode(fmt.Sprintf("server-%d", i))
	}

	// Assign 90 requests, track assignments
	assignments := make(map[string]string)
	for i := 0; i < 90; i++ {
		key := fmt.Sprintf("req-%d", i)
		node, _ := ring.AssignNode(key)
		assignments[key] = node
	}

	fmt.Println("Before adding server-3:")
	fmt.Printf("  Loads: %v\n", ring.GetLoads())
	fmt.Printf("  Max allowed: %d\n", ring.MaxLoad())

	// Add a 4th node
	ring.AddNode("server-3")

	// Reset loads and reassign
	for node := range ring.GetLoads() {
		for ring.GetLoads()[node] > 0 {
			ring.Release(node)
		}
	}

	moved := 0
	for i := 0; i < 90; i++ {
		key := fmt.Sprintf("req-%d", i)
		newNode, _ := ring.AssignNode(key)
		if assignments[key] != newNode {
			moved++
		}
	}

	fmt.Println("\nAfter adding server-3:")
	fmt.Printf("  Loads: %v\n", ring.GetLoads())
	fmt.Printf("  Max allowed: %d\n", ring.MaxLoad())
	fmt.Printf("  Keys moved: %d out of 90 (%.1f%%)\n", moved, float64(moved)/90*100)
}

// --------------------------------------------------------------------------
// TEST 5: Removing a node — observe redistribution
// --------------------------------------------------------------------------
func TestRemoveNode(t *testing.T) {
	fmt.Println("\n=== Removing a Node ===")

	ring := NewHashRing(0.25, 150)
	for i := 0; i < 4; i++ {
		ring.AddNode(fmt.Sprintf("server-%d", i))
	}

	for i := 0; i < 100; i++ {
		ring.AssignNode(fmt.Sprintf("req-%d", i))
	}

	fmt.Println("Before removing server-2:")
	fmt.Printf("  Loads: %v\n", ring.GetLoads())
	fmt.Printf("  Max allowed: %d\n", ring.MaxLoad())

	// Remove server-2
	ring.RemoveNode("server-2")

	// Reset and reassign
	for node := range ring.GetLoads() {
		for ring.GetLoads()[node] > 0 {
			ring.Release(node)
		}
	}

	for i := 0; i < 100; i++ {
		ring.AssignNode(fmt.Sprintf("req-%d", i))
	}

	fmt.Println("\nAfter removing server-2:")
	fmt.Printf("  Loads: %v\n", ring.GetLoads())
	fmt.Printf("  Max allowed: %d\n", ring.MaxLoad())
	fmt.Printf("  Node count: %d\n", ring.NodeCount())
}

// --------------------------------------------------------------------------
// TEST 6: AddNode — duplicate and state checks
// --------------------------------------------------------------------------
func TestAddNodeDuplicate(t *testing.T) {
	ring := NewHashRing(0.25, 20)

	ring.AddNode("A")
	ring.AddNode("A") // duplicate, should be a no-op

	if ring.NodeCount() != 1 {
		t.Errorf("expected 1 node after duplicate add, got %d", ring.NodeCount())
	}
}

func TestAddNodeUpdatesRing(t *testing.T) {
	ring := NewHashRing(0.25, 20)

	if ring.NodeCount() != 0 {
		t.Fatalf("expected 0 nodes on empty ring, got %d", ring.NodeCount())
	}

	ring.AddNode("A")
	ring.AddNode("B")

	if ring.NodeCount() != 2 {
		t.Errorf("expected 2 nodes, got %d", ring.NodeCount())
	}

	// Every key should resolve to one of the two nodes
	for i := 0; i < 50; i++ {
		node, err := ring.GetNode(fmt.Sprintf("key-%d", i))
		if err != nil {
			t.Fatalf("GetNode failed: %v", err)
		}
		if node != "A" && node != "B" {
			t.Errorf("unexpected node %s", node)
		}
	}
}

// --------------------------------------------------------------------------
// TEST 7: RemoveNode — verify cleanup
// --------------------------------------------------------------------------
func TestRemoveNodeCleansUp(t *testing.T) {
	ring := NewHashRing(0.25, 20)

	ring.AddNode("A")
	ring.AddNode("B")
	ring.RemoveNode("A")

	if ring.NodeCount() != 1 {
		t.Errorf("expected 1 node after removal, got %d", ring.NodeCount())
	}

	// All keys must go to B now
	for i := 0; i < 50; i++ {
		node, err := ring.AssignNode(fmt.Sprintf("key-%d", i))
		if err != nil {
			t.Fatalf("AssignNode failed: %v", err)
		}
		if node != "B" {
			t.Errorf("expected node B, got %s", node)
		}
	}
}

func TestRemoveNonExistentNode(t *testing.T) {
	ring := NewHashRing(0.25, 20)

	ring.AddNode("A")
	ring.RemoveNode("Z") // should be a no-op

	if ring.NodeCount() != 1 {
		t.Errorf("expected 1 node, got %d", ring.NodeCount())
	}
}

func TestRemoveAllNodes(t *testing.T) {
	ring := NewHashRing(0.25, 20)

	ring.AddNode("A")
	ring.RemoveNode("A")

	_, err := ring.GetNode("some-key")
	if err == nil {
		t.Error("expected error on empty ring, got nil")
	}
}

// --------------------------------------------------------------------------
// TEST 8: GetNode — read-only, no side effects
// --------------------------------------------------------------------------
func TestGetNodeDoesNotChangeLoad(t *testing.T) {
	ring := NewHashRing(0.25, 20)
	ring.AddNode("A")
	ring.AddNode("B")

	// Call GetNode many times — load should stay 0
	for i := 0; i < 100; i++ {
		_, err := ring.GetNode(fmt.Sprintf("key-%d", i))
		if err != nil {
			t.Fatalf("GetNode failed: %v", err)
		}
	}

	if ring.TotalLoad() != 0 {
		t.Errorf("expected total load 0 after GetNode calls, got %d", ring.TotalLoad())
	}

	loads := ring.GetLoads()
	for node, load := range loads {
		if load != 0 {
			t.Errorf("expected 0 load on %s, got %d", node, load)
		}
	}
}

func TestGetNodeConsistency(t *testing.T) {
	ring := NewHashRing(0.25, 150)
	for i := 0; i < 5; i++ {
		ring.AddNode(fmt.Sprintf("server-%d", i))
	}

	// Same key should return the same node every time (no load being added)
	key := "stable-key"
	first, _ := ring.GetNode(key)
	for i := 0; i < 100; i++ {
		node, _ := ring.GetNode(key)
		if node != first {
			t.Errorf("GetNode inconsistent: first=%s, got=%s on iteration %d", first, node, i)
		}
	}
}

func TestGetNodeOnEmptyRing(t *testing.T) {
	ring := NewHashRing(0.25, 20)

	_, err := ring.GetNode("key")
	if err == nil {
		t.Error("expected error on empty ring, got nil")
	}
}

// --------------------------------------------------------------------------
// TEST 9: AssignNode — load tracking
// --------------------------------------------------------------------------
func TestAssignNodeIncrementsLoad(t *testing.T) {
	ring := NewHashRing(1000.0, 20) // large ε so all go to natural node
	ring.AddNode("A")

	for i := 0; i < 10; i++ {
		_, err := ring.AssignNode(fmt.Sprintf("key-%d", i))
		if err != nil {
			t.Fatalf("AssignNode failed: %v", err)
		}
	}

	if ring.TotalLoad() != 10 {
		t.Errorf("expected total load 10, got %d", ring.TotalLoad())
	}

	loads := ring.GetLoads()
	if loads["A"] != 10 {
		t.Errorf("expected node A load 10, got %d", loads["A"])
	}
}

func TestAssignNodeRespectsCapacity(t *testing.T) {
	ring := NewHashRing(0.25, 150)
	for i := 0; i < 3; i++ {
		ring.AddNode(fmt.Sprintf("node-%d", i))
	}

	for i := 0; i < 300; i++ {
		_, err := ring.AssignNode(fmt.Sprintf("req-%d", i))
		if err != nil {
			t.Fatalf("AssignNode failed at request %d: %v", i, err)
		}
	}

	maxL := ring.MaxLoad()
	for node, load := range ring.GetLoads() {
		if load > maxL {
			t.Errorf("node %s load %d exceeds max %d", node, load, maxL)
		}
	}
}

func TestAssignNodeOnEmptyRing(t *testing.T) {
	ring := NewHashRing(0.25, 20)

	_, err := ring.AssignNode("key")
	if err == nil {
		t.Error("expected error on empty ring, got nil")
	}
}

// --------------------------------------------------------------------------
// TEST 10: Release — load decrement
// --------------------------------------------------------------------------
func TestReleaseDecrementsLoad(t *testing.T) {
	ring := NewHashRing(0.25, 20)
	ring.AddNode("A")

	ring.AssignNode("key-1")
	ring.AssignNode("key-2")
	ring.AssignNode("key-3")

	if ring.TotalLoad() != 3 {
		t.Fatalf("expected total load 3, got %d", ring.TotalLoad())
	}

	ring.Release("A")

	if ring.TotalLoad() != 2 {
		t.Errorf("expected total load 2 after release, got %d", ring.TotalLoad())
	}

	if ring.GetLoads()["A"] != 2 {
		t.Errorf("expected node A load 2 after release, got %d", ring.GetLoads()["A"])
	}
}

func TestReleaseToZeroDoesNotGoNegative(t *testing.T) {
	ring := NewHashRing(0.25, 20)
	ring.AddNode("A")

	ring.AssignNode("key-1")
	ring.Release("A")
	ring.Release("A") // extra release, should not go below 0

	if ring.TotalLoad() != 0 {
		t.Errorf("expected total load 0, got %d", ring.TotalLoad())
	}

	if ring.GetLoads()["A"] != 0 {
		t.Errorf("expected node A load 0, got %d", ring.GetLoads()["A"])
	}
}

func TestReleaseFreesCapacity(t *testing.T) {
	// Use ε=0 so capacity = ⌈avg⌉ = 1 per node with 1 ball each
	ring := NewHashRing(0.0, 20)
	ring.AddNode("A")
	ring.AddNode("B")

	// Assign 2 keys — each node gets exactly 1 (capacity=1)
	ring.AssignNode("key-1")
	ring.AssignNode("key-2")

	if ring.TotalLoad() != 2 {
		t.Fatalf("expected total load 2, got %d", ring.TotalLoad())
	}

	// Release one node's load
	loads := ring.GetLoads()
	var releasedNode string
	for node, load := range loads {
		if load > 0 {
			ring.Release(node)
			releasedNode = node
			break
		}
	}

	// Now a new assignment should be possible and land on the freed node
	node, err := ring.AssignNode("key-3")
	if err != nil {
		t.Fatalf("AssignNode failed after release: %v", err)
	}

	if node != releasedNode {
		// It's fine if it goes elsewhere, but the released node should have capacity
		if ring.GetLoads()[releasedNode] > ring.MaxLoad() {
			t.Errorf("released node %s still at max capacity", releasedNode)
		}
	}
}

func TestReleaseNonExistentNode(t *testing.T) {
	ring := NewHashRing(0.25, 20)
	ring.AddNode("A")

	// Should not panic or corrupt state
	ring.Release("Z")

	if ring.TotalLoad() != 0 {
		t.Errorf("expected total load 0, got %d", ring.TotalLoad())
	}
}

// --------------------------------------------------------------------------
// TEST 11: Effect of epsilon on load distribution
// --------------------------------------------------------------------------
func TestEpsilonEffect(t *testing.T) {
	fmt.Println("\n=== Effect of ε on Load Distribution (500 balls, 5 nodes) ===")

	epsilons := []float64{0.1, 0.25, 0.5, 1.0}

	for _, eps := range epsilons {
		ring := NewHashRing(eps, 150)
		for i := 0; i < 5; i++ {
			ring.AddNode(fmt.Sprintf("s%d", i))
		}
		for i := 0; i < 500; i++ {
			ring.AssignNode(fmt.Sprintf("key-%d", i))
		}

		loads := ring.GetLoads()
		minL, maxL := 500, 0
		for _, load := range loads {
			if load < minL {
				minL = load
			}
			if load > maxL {
				maxL = load
			}
		}

		fmt.Printf("  ε=%.2f → capacity=%d, min=%d, max=%d, spread=%d\n",
			eps, ring.MaxLoad(), minL, maxL, maxL-minL)
	}
}
