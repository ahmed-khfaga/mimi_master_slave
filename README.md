# 🧠 Mini Distributed Database System (Master-Slave) - Go

A simple distributed database system built using **Go (Golang)** with a **Master-Slave architecture** and **SQL Server** as the storage engine.

---

## 🚀 Features

- 🔹 Multiple nodes (1 Master + 2 Slaves)
- 🔹 Each node has its own independent database
- 🔹 Communication between nodes using HTTP
- 🔹 Dynamic table creation
- 🔹 Data replication across nodes
- 🔹 Fault tolerance (system continues if a slave goes down)

---

## 🏗️ Architecture

- **Master Node**
  - Handles:
    - Create Table
    - Insert
    - Delete Row
    - Drop Database
  - Replicates changes to all slaves

- **Slave Nodes**
  - Read-only (SELECT only)
  - Receive replicated data from master

---

## 🗄️ Databases

Each node connects to its own database:

| Node       | Database     |
|------------|--------------|
| Master     | node_8000    |
| Slave 1    | node_8001    |
| Slave 2    | node_8002    |

---

## ⚙️ Setup

### 1. Create databases in SQL Server

```sql
CREATE DATABASE node_8000;
CREATE DATABASE node_8001;
CREATE DATABASE node_8002;

