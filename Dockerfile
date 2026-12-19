FROM python:3.12-slim
WORKDIR /app
COPY server.py honeypots.py static/ ./static/
COPY . .
EXPOSE 8080 2222 8081 2121 4455 3307 6380
CMD ["python", "server.py", "--host", "0.0.0.0", "--port", "8080"]
