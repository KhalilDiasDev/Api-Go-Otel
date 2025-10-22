package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.20.0"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Estruturas de request e response
type TraducaoRequest struct {
	Palavra string `json:"palavra"`
}

type TraducaoResponse struct {
	Resultado string `json:"resultado"`
}

// Prometheus: contador de requisições HTTP
var httpRequests = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total de requisições HTTP por endpoint e método",
	},
	[]string{"handler", "method"},
)

func init() {
	prometheus.MustRegister(httpRequests)
}

// OpenTelemetry tracer
var tracer = otel.Tracer("servico-api")

func initTracer() func() {
	ctx := context.Background()
	endpoint := os.Getenv("OTEL_COLLECTOR_ENDPOINT")
	if endpoint == "" {
		endpoint = "otel-collector:4317"
	}

	exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithEndpoint(endpoint), otlptracegrpc.WithInsecure())
	if err != nil {
		log.Fatalf("Falha ao criar OTLP exporter: %v", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String("servico-api"),
		)),
	)

	otel.SetTracerProvider(tp)
	return func() { _ = tp.Shutdown(ctx) }
}

// Handler para /traduzir
func traduzirHandler(w http.ResponseWriter, r *http.Request) {
	httpRequests.WithLabelValues("/traduzir", r.Method).Inc() // incrementa métricas

	_, span := tracer.Start(r.Context(), "traduzirHandler")
	defer span.End()

	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var req TraducaoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	span.SetAttributes(attribute.String("palavra", req.Palavra))

	// Retorna a palavra invertida
	resp := TraducaoResponse{Resultado: reverse(req.Palavra)}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// Função auxiliar para inverter a palavra
func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func main() {
	shutdown := initTracer()
	defer shutdown()

	mux := http.NewServeMux()
	mux.HandleFunc("/traduzir", traduzirHandler)
	mux.Handle("/metrics", promhttp.Handler())

	log.Println("Servidor 'servico-api' rodando na porta :5000")
	if err := http.ListenAndServe("0.0.0.0:5000", mux); err != nil {
		log.Fatalf("Servidor falhou: %v", err)
	}
}
