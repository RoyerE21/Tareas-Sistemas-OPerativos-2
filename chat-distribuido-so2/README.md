# Chat Distribuido con WebSockets y Tolerancia a Fallos

Proyecto de investigación aplicada para el curso **Sistemas Operativos II**. Implementa un servidor de mensajería en tiempo real distribuido, tolerante a fallos y asegurado con TLS y autenticación por token.

## Arquitectura del Sistema
- **Servidores WebSocket (`server/`):** Desarrollados en Go (`gorilla/websocket`), gestionando conexiones concurrentes mediante *goroutines* y sincronización segura con `sync.Mutex`.
- **Bus de Mensajes (`redis`):** Redis Pub/Sub para replicar mensajes entre múltiples instancias del servidor en tiempo real.
- **Balanceador de Carga (`haproxy/`):** HAProxy configurado con algoritmo *round-robin*, *health checks* HTTP (`/health` cada 2s) y terminación TLS (`wss://` en puerto 8443).
- **Orquestación (`docker-compose.yml`):** Despliegue automatizado de los 4 servicios en contenedores aislados.

## Estructura del Repositorio
```text
├── docker-compose.yml   # Orquestación de Redis, 2 servidores Go y HAProxy
├── haproxy/
│   ├── haproxy.cfg      # Configuración de balanceo, TLS y health checks
│   └── server.pem       # Certificado TLS autofirmado (generado localmente)
├── server/
│   ├── Dockerfile       # Construcción multi-etapa (Go -> Alpine)
│   ├── go.mod           # Dependencias del módulo
│   └── main.go          # Código del servidor WebSocket + Redis Pub/Sub
├── tests/
│   └── load_test.js     # Pruebas de carga y latencia con k6
└── LICENSE              # Licencia Open Source MIT
```

## Guía de Despliegue y Demo Funcional

1. **Generar certificado TLS autofirmado:**
   ```bash
   openssl req -x509 -newkey rsa:2048 -nodes -keyout haproxy/key.pem -out haproxy/cert.pem -days 365 -subj "/CN=localhost"
   cat haproxy/cert.pem haproxy/key.pem > haproxy/server.pem
   rm haproxy/cert.pem haproxy/key.pem
   ```

2. **Levantar el clúster distribuido:**
   ```bash
   docker compose up -d --build
   ```

3. **Verificar seguridad (rechazo sin token):**
   ```bash
   curl -i -k https://localhost:8443/ws
   # Respuesta esperada: HTTP/2 401 (No autorizado)
   ```

4. **Ejecutar pruebas de carga con k6:**
   ```bash
   k6 run tests/load_test.js
   ```

## Resumen de Resultados Experimentales
- **Escenario A (1 instancia):** 100% éxito (203/203), latencia promedio 27.27 ms, consumo de 7.29 MiB RAM.
- **Escenario B (2 instancias balanceadas):** 100% éxito (202/202), carga de CPU distribuida (22.51% vs 20.25%), latencia promedio 102.83 ms por replicación Redis Pub/Sub.
- **Escenario C (Tolerancia a fallos):** Detección de caída en ~4s por HAProxy, continuidad de servicio sobre el nodo sobreviviente (159,791 mensajes procesados).
