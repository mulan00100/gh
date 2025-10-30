package utils

import (
        "errors"
        "os"
        "time"

        "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
        UserID int    `json:"user_id"`
        Email  string `json:"email"`
        RoleID int    `json:"role_id"`
        jwt.RegisteredClaims
}

func GenerateJWT(userID int, email string, roleID int) (string, error) {
        secret := os.Getenv("JWT_SECRET")
        if secret == "" {
                return "", errors.New("JWT_SECRET non défini dans les variables d'environnement")
        }

        expirationTime := time.Now().Add(24 * time.Hour)

        claims := &Claims{
                UserID: userID,
                Email:  email,
                RoleID: roleID,
                RegisteredClaims: jwt.RegisteredClaims{
                        ExpiresAt: jwt.NewNumericDate(expirationTime),
                        IssuedAt:  jwt.NewNumericDate(time.Now()),
                },
        }

        token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
        tokenString, err := token.SignedString([]byte(secret))
        if err != nil {
                return "", err
        }

        return tokenString, nil
}

func ValidateJWT(tokenString string) (*Claims, error) {
        secret := os.Getenv("JWT_SECRET")
        if secret == "" {
                return nil, errors.New("JWT_SECRET non défini dans les variables d'environnement")
        }

        claims := &Claims{}

        token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
                if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                        return nil, errors.New("méthode de signature invalide")
                }
                return []byte(secret), nil
        })

        if err != nil {
                return nil, err
        }

        if !token.Valid {
                return nil, errors.New("token invalide")
        }

        return claims, nil
}
