package http

import (
	"TestTask2/internal/config"
	"TestTask2/pkg/pkglog"
	"context"
	"strconv"

	"github.com/golang-jwt/jwt/v5"
	"github.com/theartofdevel/logging"

	"log/slog"
	"net/http"
	"strings"
)

type CustomClaims struct {
	jwt.RegisteredClaims
	UserID int32  `json:"user_id"`
	Email  string `json:"email"`
}

type ClaimsKey struct{}
type PageKey struct{}

// logger middleware must be placed later than middleware RealIP and early than other user's middlewares
func (srv *Server) logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log := srv.log.With(slog.Group("http",
			slog.String("remote address", r.RemoteAddr),
		))

		r = r.WithContext(context.WithValue(r.Context(), "log", log))

		next.ServeHTTP(w, r)
	})
}

func (srv *Server) paginator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log := pkglog.GetLoggerFromContext(r.Context())

		tmp := r.URL.Query().Get("p")
		if tmp == "" {
			tmp = "0"
		}

		page, err := strconv.Atoi(tmp)
		if err != nil {
			srv.sendErr(w, log, err, "Invalid page param")
			return
		}

		r = r.WithContext(context.WithValue(r.Context(), PageKey{}, int32(page)))
	})
}

func (srv *Server) jwtValidation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log := pkglog.GetLoggerFromContext(r.Context())

		t, err := srv.extractToken(r)
		if err != nil {
			err = srv.errorJSON(w, err)
			if err != nil {
				log.Error("An error occurred",
					logging.ErrAttr(err))
			}
			return
		}

		token, err := jwt.ParseWithClaims(t, &CustomClaims{}, func(token *jwt.Token) (any, error) {
			if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, ErrInvalidEncryptionAlgorithm
			}
			return config.CfgHolder.Get().JWT.Secret, nil
		},
			jwt.WithExpirationRequired(),
			jwt.WithIssuer(config.CfgHolder.Get().JWT.Iss),
			jwt.WithAudience(config.CfgHolder.Get().JWT.Aud),
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		)

		if err != nil {
			log.Error("Failed to parse JSON",
				logging.ErrAttr(err))

			err = srv.errorJSON(w, err)
			if err != nil {
				log.Error("Failed to send response",
					logging.ErrAttr(err))
			}
			return
		}

		claims, ok := token.Claims.(CustomClaims)

		if !ok || !token.Valid {
			log.Error("Invalid Token",
				logging.ErrAttr(ErrInvalidToken))

			err = srv.errorJSON(w, ErrInvalidToken, http.StatusUnauthorized)
			if err != nil {
				log.Error("Failed to send the error to the user",
					logging.ErrAttr(err))
			}
			return
		}

		r = r.WithContext(context.WithValue(r.Context(), ClaimsKey{}, claims))

		next.ServeHTTP(w, r)
	})
}

func (srv *Server) extractToken(r *http.Request) (string, error) {
	tkn := r.Header.Get("Authorization")
	if tkn == "" {
		return "", ErrNoAuthorizationHeader
	}

	components := strings.Split(tkn, " ")
	if len(components) == 2 && components[0] == "Bearer" {
		return components[1], nil
	}

	return "", ErrInvalidAuthorizationHeaderValue
}
