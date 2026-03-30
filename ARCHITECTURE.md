# System Architecture Detail

The RDBMS is designed to follow standard database theory, starting from memory-mapped files up to a high-level SQL interface.

## Core Components Overview

```mermaid
graph TD
    User([User SQL Query]) --> Parser[SQL Parser & Lexer]
    Parser --> Executor[Query Executor]
    Executor --> Table[Table Manager]
    Table --> BTree[B+ Tree Indexing]
    Table --> Slotted[Slotted Page Storage]
    BTree --> BPM[Buffer Pool Manager]
    Slotted --> BPM
    BPM --> Pager[Pager Layer]
    Pager --> File[(database.db)]
```

### 1. Storage Manager (Pager & Buffer Pool)
- The **Pager** divides the physical database file into 4096-byte pages.
- The **Buffer Pool Manager** uses an **LRU (Least Recently Used)** eviction policy to cache pages in memory.
- Pages are pinned when in use to prevent premature eviction.

### 2. Slotted Page Layout
- Variable-length records are handled using a **Slotted Page** structure:
    - **Header**: Stores the number of slots and the current end-of-free-space.
    - **Slot Array**: Grows downwards from the top of the page.
    - **Data Area**: Records are inserted from the bottom and grow upwards towards the slot array.

### 3. B+ Tree Indexing (Indexing Layer)
- Supports **$O(\log n)$** lookup for primary keys.
- Nodes are split when they exceed the capacity of a 4KB page.
- Leaf nodes are chained via **NextLeaf** pointers to support high-performance range scans.

### 4. SQL Engine
- Implemented as a **Recursive Descent Parser**.
- The Lexer handles tokenization of keywords, identifiers, and literals.
- Supports `SELECT`, `INSERT`, `CREATE`, and `JOIN`.
- **Joins**: Uses a **Nested Loop Join** strategy, scanning the outer table and looking up matching keys in the inner table index.

## Serialization
- Rows are serialized to **JSON** format before storage for simplicity in this challenge version.
- Future versions could implement a more compact binary serializer.
