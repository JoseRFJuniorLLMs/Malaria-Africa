# API Contract (Edge <-> Cloud)

## 1. Upload de Exame
**POST** `/api/v1/exams`

O dispositivo Edge envia este request quando termina de processar uma lâmina.

### Request (Multipart/Form-Data)
- **patient_data** (JSON string):
  ```json
  {
    "patient_id": "AGO-12345",
    "timestamp": "2024-03-20T10:00:00Z",
    "device_id": "microscope-01"
  }
  ```
- **image** (File): O arquivo JPEG capturado.
- **inference_result** (JSON string):
  ```json
  {
    "result": "Positive",
    "confidence": 0.89,
    "parasite_count": 12
  }
  ```

### Response
- **201 Created**:
  ```json
  {
    "exam_id": "uuid-gerado-na-nuvem",
    "status": "received"
  }
  ```
