
# 📊 Observabilidade com Go + OpenTelemetry + Prometheus + Grafana + Jaeger + Loki

Este projeto demonstra como instrumentar uma aplicação Go para coletar **métricas, logs e traces**, usando o **stack de observabilidade** moderno com Docker Compose.

---

## 🧩 Arquitetura

```
+-------------------+        +-----------------------+
|  Go Services      | --->   |  OpenTelemetry        |
|  (servico-api,    |  OTLP  |  Collector            |
|   servico-tradutor)| ----> |  → Jaeger (traces)    |
|                   |        |  → Prometheus (metrics)|
|                   |        |  → Loki (logs)        |
+-------------------+        +-----------+-----------+
                                        |
                                        v
                                  Grafana (visualização)
```

---

## 🚀 Como rodar o projeto

```bash
docker-compose up --build
```

Serviços disponíveis:

| Serviço              | URL                                              | Descrição              |
| -------------------- | ------------------------------------------------ | ---------------------- |
| **servico-api**      | [http://localhost:5000](http://localhost:5000)   | API Go principal       |
| **servico-tradutor** | [http://localhost:5001](http://localhost:5001)   | API de tradução        |
| **Prometheus**       | [http://localhost:9090](http://localhost:9090)   | Métricas               |
| **Grafana**          | [http://localhost:3000](http://localhost:3000)   | Visualização           |
| **Jaeger**           | [http://localhost:16686](http://localhost:16686) | Traces                 |
| **Loki**             | [http://localhost:3100](http://localhost:3100)   | Logs                   |
| **OTEL Collector**   | :4317 / :8889                                    | Coleta e exporta dados |

---

## 1️⃣ Acessando o Grafana

1. Acesse [http://localhost:3000](http://localhost:3000)
2. Login padrão:

   ```
   User: admin
   Password: admin
   ```
3. Troque a senha se desejar (pode pular para estudo).

---

## 2️⃣ Configurando Fontes de Dados

### 🟦 Prometheus

1. No menu lateral → **Configuration → Data Sources → Add data source**
2. Escolha **Prometheus**
3. Configure:

   ```
   Name: Prometheus
   URL: http://prometheus:9090
   Access: Server
   ```
4. Clique em **Save & Test**

### 🟧 Jaeger

1. Ainda em **Data Sources → Add data source**
2. Escolha **Jaeger**
3. Configure:

   ```
   Name: Jaeger
   URL: http://jaeger:16686
   ```
4. Clique em **Save & Test**

---

## 3️⃣ Criar um Dashboard simples

1. Clique em **+ → Dashboard → Add new panel**
2. Escolha **Prometheus** como fonte
3. Use uma query de exemplo:

   ```promql
   sum by (handler) (http_requests_total)
   ```
4. Clique em **Apply**

Agora você verá o número de requisições por endpoint (ex: `/traduzir`).

---

## 4️⃣ Testar com cURL

Envie algumas requisições:

```bash
curl -X POST http://localhost:5000/traduzir \
  -H "Content-Type: application/json" \
  -d '{"palavra":"exemplo"}'

curl -X POST http://localhost:5001/traduzir \
  -H "Content-Type: application/json" \
  -d '{"palavra":"teste"}'
```

Depois, acesse:

* **Prometheus** → [http://localhost:9090](http://localhost:9090)
* **Grafana** → veja métricas atualizadas
* **Jaeger** → veja traces do serviço `servico-api`

---

## 5️⃣ Queries PromQL mais usadas

| Objetivo                        | PromQL                                                                                           | Descrição                                |
| ------------------------------- | ------------------------------------------------------------------------------------------------ | ---------------------------------------- |
| **Requisições por endpoint**    | `sum by (handler) (http_requests_total)`                                                         | Total de requisições por rota.           |
| **Requisições por método HTTP** | `sum by (method) (http_requests_total)`                                                          | Diferencia GET, POST etc.                |
| **Taxa de requisições (req/s)** | `rate(http_requests_total[1m])`                                                                  | Requisições por segundo (último minuto). |
| **Latência média (p50)**        | `histogram_quantile(0.5, sum(rate(http_request_duration_seconds_bucket[1m])) by (le, handler))`  | Tempo médio de resposta.                 |
| **Latência p99 (alta carga)**   | `histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, handler))` | Percentil 99 de latência.                |
| **Goroutines ativas**           | `go_goroutines`                                                                                  | Número de goroutines em execução.        |
| **CPU do processo**             | `process_cpu_seconds_total`                                                                      | Tempo total de CPU consumido.            |
| **Memória residente (RAM)**     | `process_resident_memory_bytes`                                                                  | Uso de memória física.                   |
| **Heap em uso**                 | `go_memstats_heap_alloc_bytes`                                                                   | Memória heap alocada.                    |
| **Objetos alocados**            | `go_memstats_heap_objects`                                                                       | Número de objetos na heap.               |
| **Threads Go**                  | `go_threads`                                                                                     | Threads criadas pelo runtime.            |
| **GC duration média**           | `go_gc_duration_seconds_sum / go_gc_duration_seconds_count`                                      | Tempo médio de garbage collection.       |
| **FDs abertos**                 | `process_open_fds`                                                                               | File descriptors em uso.                 |

---

## 6️⃣ Logs com Loki

1. No Grafana → **Configuration → Data Sources → Add data source → Loki**
2. Configure:

   ```
   URL: http://loki:3100
   ```
3. Salve e vá em **Explore → Loki**
4. Busque logs com:

   ```
   {job="servicos-go"}
   ```
5. Você verá logs gerados pelos serviços Go.

---

## 7️⃣ Traces no Grafana

1. Vá em **Explore → Jaeger**
2. Escolha o serviço: `servico-api` ou `servico-tradutor`
3. Clique em **Find Traces**
4. Veja os spans de cada requisição (tempo, caminho, atributos OTEL).

---

## 🧠 Dica final para estudo

* Faça várias requisições para gerar dados.
* Monitore o crescimento das métricas em tempo real.
* Use os dashboards do Grafana para visualizar **CPU, memória, goroutines e latência**.
* Use o Jaeger para entender o **fluxo das requisições entre serviços**.

---

## 🧰 Tecnologias usadas

* 🟩 **Go** (instrumentado com OpenTelemetry e Prometheus)
* 🟦 **Prometheus** (métricas)
* 🟨 **Grafana** (dashboards)
* 🟧 **Jaeger** (traces distribuídos)
* 🟪 **Loki** (logs)
* ⚙️ **OpenTelemetry Collector** (pipeline de observabilidade)

---

## 📈 Resultado Esperado

Após o setup, você terá:

✅ **Métricas vivas** (requisições, CPU, memória, goroutines)
✅ **Logs estruturados** de cada serviço Go
✅ **Traces distribuídos** mostrando cada requisição do início ao fim

---

Se quiser, posso gerar um **`grafana-dashboard.json` pronto** com gráficos de:

* Requisiões por endpoint
* CPU / Memória
* Goroutines
* Latência média (p50/p99)

Quer que eu monte e te envie esse JSON para importar direto no Grafana?
