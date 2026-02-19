The "LRU Cache" (Generics & Data Structures)With the release of Go 1.18+, Generics became a vital part of the language.
`The Goal`: Implement a Least Recently Used (LRU) Cache. It should have a fixed capacity. When full, it should evict the oldest item.
`The Twist`: Use Generics ($[K \text{ comparable}, V \text{ any}]$) so your cache can store any data type (strings, images, or integers) without using interface{}.
`Key Concept`: Writing reusable, type-safe data structures.