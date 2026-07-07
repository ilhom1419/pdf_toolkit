# 23 - Multi-Language SDK Guide

This document contains brief, copy-pasteable request snippets in various programming languages to help B2B developers integrate our HTML to PDF API.

---

## 1. Go (Golang)
```go
package main

import (
	"bytes"
	"fmt"
	"net/http"
)

func main() {
	body := []byte(`{"html": "<h1>Rendered from Go SDK</h1>"}`)
	req, _ := http.NewRequest("POST", "http://localhost:8080/v1/pdf/html-to-pdf", bytes.NewBuffer(body))
	req.Header.Set("X-API-Key", "key_live_your_key_here")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("Status:", resp.Status)
}
```

---

## 2. Python
```python
import requests

url = "http://localhost:8080/v1/pdf/html-to-pdf"
headers = {
    "X-API-Key": "key_live_your_key_here",
    "Content-Type": "application/json"
}
payload = {
    "html": "<h1>Rendered from Python SDK</h1>"
}

resp = requests.post(url, json=payload, headers=headers)
print("Status:", resp.status_code)
print("Response:", resp.json())
```

---

## 3. Node.js (JavaScript)
```javascript
const axios = require('axios');

const generatePdf = async () => {
  try {
    const response = await axios.post('http://localhost:8080/v1/pdf/html-to-pdf', {
      html: '<h1>Rendered from Node.js</h1>'
    }, {
      headers: {
        'X-API-Key': 'key_live_your_key_here',
        'Content-Type': 'application/json'
      }
    });
    console.log('PDF URL:', response.data.download_url);
  } catch (error) {
    console.error('Error generating PDF:', error.message);
  }
};

generatePdf();
```

---

## 4. PHP
```php
<?php
$ch = curl_init("http://localhost:8080/v1/pdf/html-to-pdf");
$payload = json_encode(["html" => "<h1>Rendered from PHP</h1>"]);
curl_setopt($ch, CURLOPT_POSTFIELDS, $payload);
curl_setopt($ch, CURLOPT_HTTPHEADER, [
    'X-API-Key: key_live_your_key_here',
    'Content-Type: application/json'
]);
curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
$result = curl_exec($ch);
curl_close($ch);
echo $result;
?>
```

---

## 5. Shell (curl)
```bash
curl -X POST http://localhost:8080/v1/pdf/html-to-pdf \
  -H "X-API-Key: key_live_your_key_here" \
  -H "Content-Type: application/json" \
  -d '{"html": "<h1>Rendered from curl</h1>"}'
```
