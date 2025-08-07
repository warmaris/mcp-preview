package metrics

import "github.com/prometheus/client_golang/prometheus"

var (
	toolInvocationSuccess *prometheus.CounterVec
	toolInvocationFailure *prometheus.CounterVec
	toolInvocationTime    *prometheus.HistogramVec
)

func InitMetrics() {
	toolInvocationSuccess = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "tool_invocation_success",
		Help: "Counter for successful tool invocations",
	}, []string{"tool_name"})

	toolInvocationFailure = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "tool_invocation_failure",
		Help: "Counter for failed tool invocations",
	}, []string{"tool_name"})

	toolInvocationTime = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "tool_invocation_time",
		Help:    "Histogram for tool invocation times",
		Buckets: []float64{0.001, 0.01, 0.1, 1, 10},
	}, []string{"tool_name"})

	prometheus.MustRegister(
		toolInvocationSuccess,
		toolInvocationFailure,
		toolInvocationTime,
	)
}

func IncToolInvocationSuccess(toolName string) {
	toolInvocationSuccess.WithLabelValues(toolName).Inc()
}

func IncToolInvocationFailure(toolName string) {
	toolInvocationFailure.WithLabelValues(toolName).Inc()
}

func ObserveToolInvocationTime(toolName string, duration float64) {
	if duration > 0 {
		toolInvocationTime.WithLabelValues(toolName).Observe(duration)
	}
}
