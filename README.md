# Unlimited OCR Baidu - Go Client

A fast, concurrent, and robust Go CLI application for the [Baidu Unlimited-OCR](https://github.com/baidu/Unlimited-OCR) model. 

Unlimited OCR is a revolutionary model built for one-shot, long-horizon document parsing. By implementing Reference Sliding Window Attention (R-SWA), it replaces standard full attention to ensure a constant KV cache, enabling you to transcribe dozens of document pages in a single forward pass without degrading speed or memory.

This repository provides a high-performance Go-based CLI that manages the Python SGLang inference server, encodes inputs, extracts high-res 300 DPI images from multi-page PDFs, and effortlessly queues and processes large amounts of documents concurrently.

## Features

- **Blazing Fast Concurrency**: Implements worker pools to process batches of images and pages concurrently.
- **Automatic PDF Extraction**: Rasterizes multi-page PDFs into perfect 300 DPI images natively before submitting to the vision model.
- **Zero-Touch Server Management**: Automatically spawns and monitors the Python SGLang server natively within the Go client and securely tears it down upon exit.
- **Advanced OCR Modes**: Supports both `gundam` (high-res tiling) and `base` parsing parameters natively.
- **Resilient SSE Streaming**: Intelligently handles Server-Sent Events (SSE) data streaming with exponential backoff and retry capabilities.

## Prerequisites

Because the Unlimited OCR core model requires Python and SGLang to run inference, you must have the backend dependencies installed on your system.

```bash
pip install sglang
# Install other specific dependencies for Baidu's Unlimited-OCR
```

## Installation

You can install the Go client directly using the `go install` command:

```bash
go install github.com/abubakar508/go-unlimited-ocr/cmd/unlimited-ocr@latest
```

Ensure your `$(go env GOPATH)/bin` is in your system's `$PATH`.

## Usage

The application provides a unified CLI to handle both directories of images and single multi-page PDF files.

### 1. Process a Directory of Images

```bash
unlimited-ocr --image-dir ./scanned_pages --output-dir ./results --concurrency 8 --gpu "0" --image-mode gundam
```

### 2. Process a Multi-Page PDF

```bash
unlimited-ocr --pdf ./document.pdf --output-dir ./results --concurrency 4 --gpu "0"
```

### Command Line Flags

| Flag | Description | Default |
|------|-------------|---------|
| `--image-dir` | Directory containing source images (.png, .jpg, .webp, .bmp) | `""` |
| `--pdf` | Path to a single PDF document to be converted and parsed | `""` |
| `--output-dir` | Directory where markdown text results will be saved | `"./outputs"` |
| `--concurrency` | Number of simultaneous concurrent requests to SGLang | `8` |
| `--gpu` | Target CUDA device ID(s) to pass to SGLang | `"0"` |
| `--model-dir` | The HuggingFace/Local path for the Unlimited-OCR model | `"baidu/Unlimited-OCR"` |
| `--image-mode` | Parsing mode: `gundam` for high-res tiling, or `base` | `"gundam"` |
| `--server-log` | File path to dump the python SGLang server output logs | `"./log/sglang_server.log"` |

## Architecture

- **`cmd/unlimited-ocr`**: Bootstraps the application, parses flags via Cobra, and manages the execution pipeline and WaitGroups.
- **`internal/client`**: Implements the HTTP interaction with SGLang's `/v1/chat/completions` endpoint, pushing payloads, handling SSE streaming, and exponential backoffs.
- **`internal/pdf`**: Interfaces with `unidoc` to securely unpack, render, and compress PDF vector/text layers into flattened 300 DPI PNG components required by the Vision model.
- **`internal/server`**: Interfaces with `os/exec` to fork the Python SGLang inference backend natively, capturing its stdout/stderr and orchestrating graceful process shutdowns.
- **`internal/image`**: Performs robust Mime-Type detections and fast base64 encodings to satisfy the VLM requirements.

## Acknowledgements

- Model Architecture & R-SWA by [Baidu](https://github.com/baidu/Unlimited-OCR)
- Inference backend powered by [SGLang](https://github.com/sgl-project/sglang)
