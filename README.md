# FinTech-Lite

[![Go Version](https://img.shields.io/badge/Go-1.25+-blue.svg)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

Lightweight financial application for personal expense tracking and analytics, built with Go, Gin, Docker, and Kubernetes.

## 🚀 Features

- 📊 Financial transaction accounting (income/expenses)
- 📈 Expense analytics by category
- 🐳 Full Docker containerization
- ☸️ Kubernetes orchestration
- 🧪 Comprehensive test coverage
- 📱 RESTful API

## 🛠 Tech Stack

- **Backend**: Go 1.25+, Gin Web Framework
- **Database**: SQLite 
- **Containerization**: Docker, Docker Compose
- **Orchestration**: Kubernetes
- **Testing**: Native Go testing

## 📦 Quick Start

git clone https://github.com/1racker/fintech-lite.git
cd fintech-lite

docker-compose up -d

curl http://localhost:9890/api/transactions

## 🐳 Docker Deployment

# Build and run with Docker Compose
docker-compose up --build

# Or build manually
docker build -t fintech-lite .
docker run -p 9890:9890 fintech-lite