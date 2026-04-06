# CloudStore CLI

A Go-based command-line tool for interacting with Amazon S3.  
This project allows users to upload, download, and manage files in S3 buckets directly from the terminal.

## 🚀 Overview

CloudStore CLI is designed to simulate real-world cloud operations by integrating with AWS S3 using the AWS SDK for Go (v2). It provides a simple interface for common storage tasks and demonstrates practical knowledge of cloud services, authentication, and file handling.

This project was built to strengthen hands-on experience with AWS and backend development using Go.

---

## 🛠️ Features

- Upload files to an S3 bucket  
- Download files from an S3 bucket *(if implemented)*  
- List objects in a bucket *(if implemented)*  
- Command-line interface using Cobra  
- AWS authentication via CLI configuration  
- Structured codebase with service abstraction  

---

## 🧱 Tech Stack

- Go (Golang)
- AWS SDK for Go v2
- Amazon S3
- Cobra CLI framework

---

## ⚙️ Setup

### 1. Install AWS CLI

Download and install AWS CLI:
https://aws.amazon.com/cli/

---

### 2. Configure AWS credentials

```bash
aws configure

Enter:

Access Key ID
Secret Access Key
Region (e.g. us-east-1)
3. Create an S3 bucket
aws s3 mb s3://your-bucket-name --region us-east-1
4. Clone and run
git clone https://github.com/YOUR_USERNAME/cloudstore-cli.git
cd cloudstore-cli

go run . upload --bucket your-bucket-name --file test.txt
📦 Usage
Upload a file
cloudstore upload --bucket <bucket-name> --file <file-path>

Example:

cloudstore upload --bucket jacil-cloudstore-demo --file test.txt
🧠 What This Project Demonstrates
Integration with AWS services (S3)
Secure credential handling using AWS configuration
CLI application design using Cobra
File I/O operations in Go
Error handling and service abstraction
Understanding of cloud storage workflows
🔮 Future Improvements (V2)
Add file download command
Add object listing with prefixes
Add delete functionality
Support custom object keys
Improve error handling and logging
Add progress indicators for uploads/downloads
Add support for environment-based configuration
Package as installable CLI tool


📌 Motivation

This project was built as part of my transition into cloud and infrastructure-focused roles. It reflects my interest in combining software development with cloud technologies, particularly AWS.

👤 Author

Jacil Perez
GitHub: https://github.com/Jantonio14
