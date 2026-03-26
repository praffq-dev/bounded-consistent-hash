package main

import (
	"fmt"
	"hash/crc32"
	"math"
	"sort"
	"sync"
)

type HashRing struct {
	mu sync.RWMutex

	// epsilon controls the capacity of the node
	epsilon float64

	replicas int

	ring []uint32

	ringMap map[uint32]string // hash position -> Node name

	nodeLoad map[string]int // Node name -> load on node

	totalLoad int // total load across all nodes

	nodes map[string]bool // set of nodes
}

func NewHashRing(epsilon float64, replicas int) *HashRing {
	return &HashRing{
		epsilon:  epsilon,
		replicas: replicas,
		ringMap:  make(map[uint32]string),
		nodeLoad: make(map[string]int),
		nodes:    make(map[string]bool),
	}
}

func hashKey(key string) uint32 {
	return crc32.ChecksumIEEE([]byte(key))
}

func (h *HashRing) maxLoad() int {
	if len(h.nodes) == 0 {
		return 0
	}

	avgLoad := float64(h.totalLoad) / float64(len(h.nodes))

	maxLoad := int(math.Ceil(avgLoad * (1 + h.epsilon)))

	// Max Load should never be less than 1
	if maxLoad < 1 {
		maxLoad = 1
	}
	return maxLoad
}

func (h *HashRing) AddNode(nodeName string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.nodes[nodeName] {
		return
	}

	h.nodes[nodeName] = true
	h.nodeLoad[nodeName] = 0

	for i := 0; i < h.replicas; i++ {
		replicaKey := fmt.Sprintf("%s-%d", nodeName, i)
		hash := hashKey(replicaKey)
		h.ring = append(h.ring, hash)
		h.ringMap[hash] = nodeName
	}

	// We sort the array so we can use Binary Search on it for faster traversal
	sort.Slice(h.ring, func(i, j int) bool {
		return h.ring[i] < h.ring[j]
	})
}

func (h *HashRing) RemoveNode(nodeName string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.nodes[nodeName] {
		return
	}

	delete(h.nodes, nodeName)
	delete(h.nodeLoad, nodeName)

	newRing := make([]uint32, 0, len(h.ring))

	for _, hash := range h.ring {
		if h.ringMap[hash] == nodeName {
			delete(h.ringMap, hash)
		} else {
			newRing = append(newRing, hash)
		}
	}
	h.ring = newRing
}

func (h *HashRing) GetNode(key string) (string, error) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if len(h.ring) == 0 {
		return "", fmt.Errorf("ring is empty, no nodes found")
	}

	hash := hashKey(key)
	maxLoad := h.maxLoad()

	idx := sort.Search(len(h.ring), func(i int) bool {
		return h.ring[i] >= hash
	})

	for i := 0; i < len(h.ring); i++ {
		pos := (idx + i) % len(h.ring)

		node := h.ringMap[h.ring[pos]]

		if h.nodeLoad[node] >= maxLoad {
			continue
		}
		return node, nil
	}
	return "", fmt.Errorf("all nodes are at max capacity")
}

// In real system we use it when a request arrives
func (h *HashRing) AssignNode(key string) (string, error) {

	node, err := h.GetNode(key)
	if err != nil {
		return "", err
	}

	h.mu.Lock()
	h.nodeLoad[node]++
	h.totalLoad++
	h.mu.Unlock()

	return node, nil
}

// In a real system we use it when the response leave the server
func (h *HashRing) Release(nodeName string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.nodeLoad[nodeName] > 0 {
		h.nodeLoad[nodeName]--
		h.totalLoad--
	}
}

func (h *HashRing) GetLoads() map[string]int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	loads := make(map[string]int)
	for k, v := range h.nodeLoad {
		loads[k] = v
	}
	return loads
}

func (h *HashRing) TotalLoad() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.totalLoad
}

func (h *HashRing) MaxLoad() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.maxLoad()
}

func (h *HashRing) NodeCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.nodes)
}
