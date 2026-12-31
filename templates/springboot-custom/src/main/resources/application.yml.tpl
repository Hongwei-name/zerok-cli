spring:
  application:
    name: {{ .ProjectSlug }}

server:
{{- if .FullstackBackend }}
  address: ${BACKEND_HOST:127.0.0.1}
  port: ${BACKEND_PORT:8080}
{{- else }}
  port: 8080
{{- end }}
