import http, { RefinedResponse } from "k6/http";
import { check } from "k6";

const URL = "http://loadbalancer:8080/";

export const options = {
  scenarios: {
    smoke: {
      executor: "constant-vus",
      vus: 1,
      duration: "30s",
      exec: "hit",
      startTime: "0s",
    },
    baseline: {
      executor: "constant-arrival-rate",
      rate: 250,
      timeUnit: "1s",
      duration: "1m",
      preAllocatedVUs: 100,
      maxVUs: 100,
      exec: "hit",
    },
    stress: {
      executor: "ramping-arrival-rate",
      startRate: 100,
      timeUnit: "1s",
      preAllocatedVUs: 200,
      maxVUs: 3000,
      exec: "hit",
      stages: [
        { target: 500, duration: "1m" },
        { target: 1000, duration: "1m" },
        { target: 2000, duration: "1m" },
        { target: 4000, duration: "1m" }, // keep going until it breaks
      ],
    },
    breakpoint: {
      executor: "ramping-arrival-rate",
      startRate: 50,
      timeUnit: "1s",
      preAllocatedVUs: 500,
      maxVUs: 10000,
      stages: [{ target: 10000, duration: "10m" }], // linear: around 16 req/s added per second
      exec: "hit",
    },
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(95)<200", "p(99)<500"],
    dropped_iterations: ["count<1"], // generator couldn't keep up
  },
};

export function hit() {
  const res = http.get(URL);
  check(res, { ok: (r: any) => r.status === 200 });
}
