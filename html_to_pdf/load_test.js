import http from 'k6/http';
import { check, sleep } from 'k6';

// 1. Load Test Configurations: Ramping up VUs (100 -> 500 -> 1000)
export const options = {
  stages: [
    { duration: '30s', target: 100 },  // Ramp up to 100 VUs
    { duration: '1m', target: 500 },   // Ramp up to 500 VUs
    { duration: '1m', target: 1000 },  // Ramp up to 1000 VUs
    { duration: '30s', target: 0 },    // Cool down
  ],
  thresholds: {
    http_req_failed: ['rate<0.05'],    // Error rate must be less than 5%
    http_req_duration: ['p(95)<5000'], // 95% of requests must complete below 5 seconds
  },
};

const BASE_URL = 'http://localhost:8080';
const API_KEY = 'pro-key-456'; // Using seeded pro tier key

export default function () {
  const url = `${BASE_URL}/v1/pdf/html-to-pdf`;
  
  // Render simple HTML payload
  const payload = JSON.stringify({
    html: '<html><body><h1>Load Testing B2B HTML to PDF API</h1><p>Testing concurrent performance under heavy VU loads.</p></body></html>',
    page_size: 'A4',
    orientation: 'portrait',
    print_background: true,
  });

  const params = {
    headers: {
      'Content-Type': 'application/json',
      'X-API-Key': API_KEY,
      'X-Execution-Mode': 'sync', // test synchronous rendering latency
    },
  };

  const res = http.post(url, payload, params);

  check(res, {
    'status is 201 Created': (r) => r.status === 201,
    'has download_url': (r) => {
      const body = JSON.parse(r.body);
      return body.download_url !== undefined;
    },
  });

  // Wait 1 second between iterations to simulate real user behavior
  sleep(1);
}
