package main

import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "testing"
)
func TestGasPrice(t *testing.T){
 for _,c:=range []struct{chain,price,want string}{
  {"0x1","0x2540be400","10000000000"},
  {"0x89","0x1",""},
  {"0x1","0x0",""},
  {"0x1","0x01",""},
  {"0x1","0x10000000000000000",""},
 }{
  server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
   var req struct{Method string}
   if json.NewDecoder(r.Body).Decode(&req)!=nil {w.WriteHeader(400);return}
   value:=c.chain
   if req.Method=="eth_gasPrice"{value=c.price}
   _=json.NewEncoder(w).Encode(map[string]any{"jsonrpc":"2.0","id":1,"result":value})
  }))
  got,err:=readGasPrice(context.Background(),RPC{server.URL,server.Client()})
  server.Close()
  if got!=c.want||(err!=nil)!=(c.want==""){t.Fatalf("%+v: got %s err %v",c,got,err)}
 }
}
