# 00 - Project Overview

## 1. Introduction
This project is a high-throughput, secure, and scalable **HTML → PDF Render API** service. The system accepts HTML strings, HTML files, or ZIP projects (containing assets like CSS, JavaScript, and images) and converts them into professional-quality PDF documents using Chromium (Playwright).

## 2. Business Value
B2B platforms and large enterprises frequently need to generate dynamic PDF reports, invoices, contracts, or certificates. This project solves critical business challenges:
- **Scalability**: Generate reports concurrently in seconds.
- **Observability**: Track exactly which client is consuming system resources.
- **Security**: Complete protection from web vulnerabilities such as SSRF, XSS, and ZIP bomb attacks.

## 3. Key Features
- **Synchronous & Asynchronous Rendering**: Request immediate PDF generation (Sync) or queue heavy documents for background generation (Async).
- **Webhooks**: Automatically post pre-signed PDF download links to client servers when async rendering finishes.
- **S3 / MinIO & Local Storage**: Save PDF files on cloud-native or local storage with temporary pre-signed URL access.
- **Admin API Key Management**: Complete CRUD operations for API keys mapped to custom client tiers (free, pro, enterprise).
