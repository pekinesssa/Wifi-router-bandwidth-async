"""
Views for bandwidth processing service
"""
import time
import random
import json
import logging
import threading
import requests
from django.http import JsonResponse
from django.views.decorators.csrf import csrf_exempt
from django.views.decorators.http import require_http_methods
from django.conf import settings

logger = logging.getLogger(__name__)


# Константы для расчета пропускной способности
SIMULTANEOUS_USE_COEFF = 0.7

LOAD_TYPE_WEIGHTS = {
    1: 5.0,   # LoadTypeLow
    2: 15.0,  # LoadTypeMedium
    3: 25.0,  # LoadTypeHigh
}


def calculate_bandwidth(connections):
    """
    Расчет рекомендуемой пропускной способности
    на основе устройств и типов нагрузки
    """
    total_bandwidth_requirement = 0

    for conn in connections:
        device_count = conn.get('device_count', 1)
        load_type = conn.get('load_type', 1)

        weight = LOAD_TYPE_WEIGHTS.get(load_type, 5.0)
        total_bandwidth_requirement += device_count * weight

    recommended_bandwidth = total_bandwidth_requirement * SIMULTANEOUS_USE_COEFF

    # Добавляем случайный фактор (±10%)
    random_factor = random.uniform(0.9, 1.1)
    recommended_bandwidth *= random_factor

    # Округляем до 2 знаков
    return round(recommended_bandwidth, 2)


def process_bandwidth_async(estimate_id, connections):
    """
    Асинхронная обработка расчета пропускной способности
    с задержкой 5-10 секунд
    """
    try:
        # Задержка 5-10 секунд (имитация сложных вычислений)
        delay = random.uniform(5, 10)
        logger.info(f"Processing estimate {estimate_id} with delay {delay:.2f} seconds")
        time.sleep(delay)

        # Вычисление пропускной способности
        total_bandwidth = calculate_bandwidth(connections)

        # Случайный результат: 90% успех, 10% неудача
        processing_status = "success" if random.random() > 0.1 else "failure"

        if processing_status == "failure":
            # При неудаче возвращаем минимальное значение
            total_bandwidth = 10.0

        logger.info(f"Calculated bandwidth for estimate {estimate_id}: {total_bandwidth} Mbps, status: {processing_status}")

        # Отправка результата в основной сервис
        send_result_to_main_service(estimate_id, total_bandwidth, processing_status)

    except Exception as e:
        logger.error(f"Error processing estimate {estimate_id}: {str(e)}")
        # При ошибке отправляем минимальное значение
        send_result_to_main_service(estimate_id, 10.0, "failure")


def send_result_to_main_service(estimate_id, total_bandwidth, processing_status):
    """
    Отправка результата в основной Go сервис
    """
    try:
        url = f"{settings.MAIN_SERVICE_URL}/api/async/result"

        payload = {
            "estimate_id": estimate_id,
            "total_bandwidth": total_bandwidth,
            "processing_status": processing_status
        }

        headers = {
            "Content-Type": "application/json",
            "X-Service-Token": settings.SERVICE_TOKEN
        }

        response = requests.post(url, json=payload, headers=headers, timeout=10)

        if response.status_code == 200:
            logger.info(f"Successfully sent result for estimate {estimate_id} to main service")
        else:
            logger.error(f"Failed to send result to main service: {response.status_code} - {response.text}")

    except Exception as e:
        logger.error(f"Error sending result to main service: {str(e)}")


@csrf_exempt
@require_http_methods(["POST"])
def process_bandwidth_estimate(request):
    """
    HTTP метод для запуска асинхронной обработки заявки

    Ожидает JSON:
    {
        "estimate_id": 123,
        "connections": [
            {
                "device_count": 5,
                "load_type": 2
            }
        ]
    }
    """
    try:
        data = json.loads(request.body)

        estimate_id = data.get('estimate_id')
        connections = data.get('connections', [])

        if not estimate_id:
            return JsonResponse({
                'error': 'estimate_id is required'
            }, status=400)

        if not connections:
            return JsonResponse({
                'error': 'connections list cannot be empty'
            }, status=400)

        # Запускаем обработку в отдельном потоке
        thread = threading.Thread(
            target=process_bandwidth_async,
            args=(estimate_id, connections)
        )
        thread.daemon = True
        thread.start()

        logger.info(f"Started async processing for estimate {estimate_id}")

        return JsonResponse({
            'message': 'Bandwidth calculation started',
            'estimate_id': estimate_id,
            'status': 'processing'
        }, status=202)

    except json.JSONDecodeError:
        return JsonResponse({
            'error': 'Invalid JSON'
        }, status=400)
    except Exception as e:
        logger.error(f"Error in process_bandwidth_estimate: {str(e)}")
        return JsonResponse({
            'error': 'Internal server error'
        }, status=500)


@require_http_methods(["GET"])
def health_check(request):
    """
    Health check endpoint
    """
    return JsonResponse({
        'status': 'healthy',
        'service': 'bandwidth-processor'
    })
