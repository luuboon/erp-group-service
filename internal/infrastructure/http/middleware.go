package http

import (
	"net/http"
	"os"

	"github.com/luuboon/erp-group-service/internal/dto"
)

// GatewayOnly verifica que el request viene del Gateway.
// Igual que en el User Service — el Group Service no debe ser
// accesible directamente desde internet.
func GatewayOnly(next http.Handler) http.Handler {
	secret := os.Getenv("GATEWAY_SECRET")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if secret == "" {
			next.ServeHTTP(w, r)
			return
		}
		if r.Header.Get("X-Gateway-Secret") != secret {
			dto.Forbidden(w, "Acceso denegado: solo el Gateway puede llamar este servicio")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// GetRequesterID obtiene el ID del usuario que hace el request.
// El Gateway lo inyecta en X-User-Id después de validar el JWT.
func GetRequesterID(r *http.Request) string {
	return r.Header.Get("X-User-Id")
}
