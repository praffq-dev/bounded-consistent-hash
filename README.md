# bounded-hash-ring

A Go implementation of Google's **Consistent Hashing with Bounded Loads** algorithm, based on the paper by Mirrokni, Thorup, and Zadimoghaddam ([arXiv:1608.01350](https://arxiv.org/abs/1608.01350)).

Standard consistent hashing can produce highly uneven load distributions — some nodes receive 2–3× more traffic than others. This implementation adds a tunable capacity bound so that **no node ever exceeds `⌈avg_load × (1 + ε)⌉` requests**, while still preserving the consistency and minimal-disruption properties of consistent hashing.

> **TL;DR** — drop-in consistent hashing that guarantees bounded max load per node.

## How It Works

Nodes and keys are hashed onto a ring (using CRC-32). Each node is placed at multiple virtual positions (replicas) for better distribution. When a key is looked up:

1. Walk clockwise from the key's hash position.
2. Check each candidate node's current load against the computed capacity.
3. Assign the key to the **first node with spare capacity**.

The capacity of each node is dynamically computed as:

```
max_load = ⌈(total_load / num_nodes) × (1 + ε)⌉
```

The parameter **ε (epsilon)** controls the trade-off:

| ε value | Uniformity | Consistency | Use case |
|---------|------------|-------------|----------|
| Small (0.1) | Very even loads | More key movement on changes | Strict balancing requirements |
| Large (1.0+) | Less even (closer to vanilla CH) | Fewer key movements | Cache-heavy, minimize disruption |

## Running Tests

```bash
go test -v
```

The test suite demonstrates the key properties of the algorithm:

| Test | What it shows |
|------|---------------|
| `TestBasicAssignment` | Step-by-step ball allocation matching the paper's example |
| `TestBoundedLoadGuarantee` | No node exceeds the capacity bound under 1000 requests |
| `TestCompareWithUnbounded` | Side-by-side comparison with vanilla consistent hashing |
| `TestAddNode` | Minimal key redistribution when a node joins |
| `TestRemoveNode` | Graceful redistribution when a node leaves |
| `TestEpsilonEffect` | Impact of different ε values on load spread |

### Sample Output

```
=== Comparing Bounded vs Unbounded ===

Unbounded (regular consistent hashing):
  server-0      198
  server-1      232
  server-2      120
  server-3      179
  server-4      271
  Spread: min=120, max=271, ratio=2.26x

Bounded (ε=0.25):
  server-0      186
  server-1      211
  server-2      139
  server-3      220
  server-4      244
  Spread: min=139, max=244, ratio=1.76x
  Max allowed: 250
```

```
=== Effect of ε on Load Distribution (500 balls, 5 nodes) ===
  ε=0.10 → capacity=111, min=80, max=110, spread=30
  ε=0.25 → capacity=125, min=75, max=125, spread=50
  ε=0.50 → capacity=150, min=76, max=129, spread=53
  ε=1.00 → capacity=200, min=76, max=134, spread=58
```

## References

- 📄 **Paper**: [Consistent Hashing with Bounded Loads](https://arxiv.org/abs/1608.01350) — Vahab Mirrokni, Mikkel Thorup, Morteza Zadimoghaddam (2016)
- 📝 **Google Research Blog**: [Consistent Hashing with Bounded Loads](https://research.google/blog/consistent-hashing-with-bounded-loads/)