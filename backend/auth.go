package main

import (
 "crypto/sha256"
 "crypto/subtle"
 "net/http"
)

func protectAPI(next http.Handler, key string) http.Handler {
 expected := sha256.Sum256([]byte(key))
 return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  if r.URL.Path == "/health" {
   next.ServeHTTP(w,r)
   return
  }
  if key == "" {
   // Local development only: bind to loopback and do not expose to public ingress.
   next.ServeHTTP(w,r)
   return
  }
  provided := sha256.Sum256([]byte(r.Header.Get("X-Cyber-Key")))
  if subtle.ConstantTimeCompare(expected[:],provided[:]) != 1 {
   w.Header().Set("Content-Type","application/json")
   w.Header().Set("Cache-Control","no-store")
   w.WriteHeader(http.StatusUnauthorized)
   _,_ = w.Write([]byte("{\"error\":\"Unauthorized\"}\n"))
   return
  }
  next.ServeHTTP(w,r)
 })
}
