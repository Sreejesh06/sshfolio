# Aegis

**Event-Driven Backend · Geospatial · Payments**

> A parametric income protection platform for Q-Commerce delivery workers.

### The Problem
Traditional insurance requires workers to manually submit claims and prove income loss, which is slow and subjective.

### Architecture
Aegis watches objective events affecting a worker's **H3 geographic cell**. When a predefined condition is reached, the system automatically triggers a payout.

```text
Worker → React Native → NestJS Backend → Kafka → Trigger Engine → Fraud Checks → PostgreSQL → Razorpay UPI
```

### Trigger Engine
Events are logged through **Kafka** and used as objective triggers:
* **Rainfall**: > 15 mm/hour for 30 mins
* **AQI**: Above 300 for 2 hours
* **Platform Activity**: > 80% drop over 45 mins

### Fraud Detection
Before payout, the system checks for:
* **GPS Spoofing**: `> 50 km/h` between consecutive points
* **Claim Flooding**: More than two claims in 24 hours
* **Device Mismatch**: Fingerprint matching across workers

### Stack
* React Native, Node.js, NestJS
* PostgreSQL, Kafka
* H3, Razorpay, IMD APIs
