# 🧠 Mini Distributed Database System (Master-Slave) - Go

A distributed database system built using **Go (Golang)** with a **Master-Slave architecture**, integrated with **SQL Server** and extended with a **.NET worker node**.

---

## 🚀 Features

* 🔹 Master-Slave distributed architecture
* 🔹 Multiple nodes (1 Master + 2 Go Slaves + optional .NET Slave)
* 🔹 Each node has its own independent SQL Server database
* 🔹 HTTP-based communication between nodes
* 🔹 Dynamic table creation
* 🔹 Data replication (Create, Insert, Delete, Drop)
* 🔹 Fault tolerance (system continues if a node fails)
* 🔹 Concurrent replication using **Goroutines & Channels**
* 🔹 Cross-platform node support (**Go + .NET**)

---

## 🏗️ Architecture

### 🟢 Master Node

Responsible for:

* Create Table
* Insert Data
* Delete Row
* Drop Table

➡️ Replicates all changes to slaves

---

### 🔵 Go Slave Nodes

* Maintain their own databases
* Receive replication from master
* Serve read requests (SELECT)

---

### 🟣 .NET Slave Node (Bonus)

* Acts as an external worker node
* Receives replication via HTTP
* Executes SQL queries on its own database
* Supports:

  * Create Table
  * Insert
  * Select

---

## 🔄 Replication Flow

| Operation    | Endpoint            |
| ------------ | ------------------- |
| Create Table | `/replicate-create` |
| Insert       | `/replicate`        |
| Delete Row   | `/replicate-delete` |
| Drop Table   | `/replicate-drop`   |

---

## ⚡ Concurrency

Replication is implemented using:

* **Goroutines** → parallel requests to slaves
* **Channels** → collect results and handle failures

---

## 🗄️ Databases

Each node connects to its own database:

| Node       | Database    |
| ---------- | ----------- |
| Master     | node_8000   |
| Slave 1    | node_8001   |
| Slave 2    | node_8002   |
| .NET Slave | node_dotnet |

---

## ⚙️ Setup

### 1. Create databases in SQL Server

```sql
CREATE DATABASE node_8000;
CREATE DATABASE node_8001;
CREATE DATABASE node_8002;
CREATE DATABASE node_dotnet;
```

---

### 2. Run Nodes

#### Master

```bash
go run . 8000 master
```

#### Slave 1

```bash
go run . 8001 slave
```

#### Slave 2

```bash
go run . 8002 slave
```

#### .NET Slave

```bash
dotnet run
```

---

## 🧪 API Examples

### ➤ Create Table

```http
POST /create-table
```

```json
{
  "name": "users",
  "columns": ["id", "name"]
}
```

---

### ➤ Insert

```http
POST /insert
```

```json
{
  "table": "users",
  "record": {
    "id": "1",
    "name": "Ali"
  }
}
```

---

### ➤ Select

```http
GET /select?table=users
```

---

### ➤ Delete Row

```http
POST /delete
```

```json
{
  "table": "users",
  "id": "1"
}
```

---

### ➤ Drop Table

```http
POST /drop-table
```

```json
{
  "table": "users"
}
```

---

## ⚠️ Notes

* Master is the only node allowed to write operations
* Slaves are read-only
* Replication is asynchronous (may cause eventual consistency)
* CREATE operations are handled synchronously to avoid race conditions

---

## 🎯 Key Concepts Demonstrated

* Distributed Systems
* Replication
* Fault Tolerance
* Concurrency (Goroutines & Channels)
* Cross-language communication (Go ↔ .NET)

---

## 🏁 Conclusion

This project demonstrates a simple yet powerful distributed database system with:

✔ Master-Slave architecture
✔ Real database integration (SQL Server)
✔ Concurrent replication
✔ Cross-platform extensibility

---

## 👨‍💻 Author

Built using Go & .NET for educational purposes.
