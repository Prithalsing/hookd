import http from 'k6/http';
import { check } from 'k6';

export let options = {
    stages: [
        { duration: '10s', target: 10 },   // ramp to 10 users
        { duration: '30s', target: 10 },   // hold for 30s
        { duration: '10s', target: 50 },   // ramp to 50 users
        { duration: '30s', target: 50 },   // hold for 30s
        { duration: '10s', target: 0 },    // ramp down
    ],
    thresholds: {
        http_req_duration: ['p(95)<100'],  // 95% of requests under 100ms
        http_req_failed: ['rate<0.01'],  // less than 1% errors
    },
};

export default function () {
    let innerPayload = JSON.stringify({ order_id: Math.random() * 10000 });
    let payload = JSON.stringify({
        event_type: 'order.created',
        payload: innerPayload
    });
    let res = http.post('http://localhost:8000/events', payload, {
        headers: { 'Content-Type': 'application/json' },
    });
    check(res, { 'status is 200': r => r.status === 200 });
}