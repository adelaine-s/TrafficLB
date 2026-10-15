FROM grafana/k6:latest

WORKDIR /app

COPY k6.ts ./

CMD ["run", "k6.ts"]