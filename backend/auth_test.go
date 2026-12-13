package main

import (
 "net/http"
 "net/http/httptest"
 "testing"
)

func TestProtectAPI(t *testing.T) {
 h:=protectAPI(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.WriteHeader(204)}),"fixture-key")
 for _,c:=range []struct{path,key string; status int}{
  {"/health","",204},{"/v1/split","",401},{"/v1/split","wrong",401},{"/v1/split","fixture-key",204},
 } {
  r:=httptest.NewRequest("GET",c.path,nil)
  r.Header.Set("X-Cyber-Key",c.key)
  w:=httptest.NewRecorder()
  h.ServeHTTP(w,r)
  if w.Code!=c.status {t.Fatalf("%s: got %d expected %d",c.path,w.Code,c.status)}
 }
}
