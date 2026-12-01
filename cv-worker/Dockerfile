FROM pytorch/pytorch:2.5.1-cpu

WORKDIR /app
COPY requirements.txt ./
RUN pip install --no-cache-dir -r requirements.txt
COPY src ./src
COPY training ./training
COPY models ./models
ENV PYTHONPATH=/app
CMD ["python", "-m", "src.worker"]
