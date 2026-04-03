# Database Clear and Seed Guide

This guide explains how to clear the local database and run demo data seeding.

## Seeded Demo Credentials

- Shared password for all demo users: `Demo@123`

| Role | Email | Password |
|------|-------|----------|
| customer | `demo-customer@goorder.local` | `Demo@123` |
| customer | `demo-customer-ar@goorder.local` | `Demo@123` |
| store_owner | `demo-owner@goorder.local` | `Demo@123` |
| store_owner | `demo-owner2@goorder.local` | `Demo@123` |
| store_owner | `demo-owner3@goorder.local` | `Demo@123` |
| driver | `demo-driver@goorder.local` | `Demo@123` |
| driver | `demo-driver2@goorder.local` | `Demo@123` |
| driver | `demo-driver3@goorder.local` | `Demo@123` |
| admin | `demo-admin@goorder.local` | `Demo@123` |

## Option A: Seed Only (No Reset)

Run this when the database already exists and migrations are applied:

```powershell
go run cmd/seed/main.go
```

The seeder is idempotent. Re-running it only creates missing records.

## Option B: Clear + Migrate + Seed (PowerShell)

Use this when you want a fresh local database:

```powershell
docker compose down postgres -v
docker compose up -d postgres
Start-Sleep -Seconds 3
docker compose up migrate
go run cmd/seed/main.go
```

## Optional: Verify Idempotency

Run seed twice. The second run should report no new entities created:

```powershell
go run cmd/seed/main.go
go run cmd/seed/main.go
```
