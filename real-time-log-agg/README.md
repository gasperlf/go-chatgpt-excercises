The "Real-time Log Aggregator" (Streaming & Mutexes)
Build a tool that reads from multiple "log files" (simulated by goroutines) and counts the occurrences of specific keywords (e.g., "ERROR", "INFO").

The Goal: Multiple workers find keywords and must update a single global counter map.

The Twist: You cannot use channels for the final count. You must use sync.Mutex or sync/atomic to prevent Data Races.

[Key Concept: Understanding when shared memory (Mutex) is better than communication (Channels).](https://dev.to/gkoos/channels-vs-mutexes-in-go-the-big-showdown-338n#:~:text=Multiple%20goroutines%20updating%20the%20same,shared%20state%2C%20channels%20for%20communication.)