package main

import "math/big"

// Compare candidate plans, not realized execution. Differences are signed raw
// output units; gross improvement is relative to the best single gross output.
type RouteAnalytics struct {
 SinglePlans int `json:"singlePlans"`
 SplitPlans int `json:"splitPlans"`
 BestSingleGross string `json:"bestSingleGross"`
 BestSplitGross string `json:"bestSplitGross,omitempty"`
 GrossDelta string `json:"grossDelta,omitempty"`
 GrossDeltaBps string `json:"grossDeltaBps,omitempty"`
 BestSingleNetWETH string `json:"bestSingleNetWeth,omitempty"`
 BestSplitNetWETH string `json:"bestSplitNetWeth,omitempty"`
 NetDeltaWETH string `json:"netDeltaWeth,omitempty"`
}
func summarizePlans(plans []SplitPlan) RouteAnalytics {
 var a RouteAnalytics
 var single, split, sn, dn *big.Int
 max := func(old *big.Int, raw string) *big.Int {
  v, ok := new(big.Int).SetString(raw,10)
  if !ok { return old }
  if old == nil || v.Cmp(old)>0 { return v }
  return old
 }
 for _,p := range plans {
  switch len(p.Legs) {
  case 1:
   a.SinglePlans++; single=max(single,p.AmountOut);sn=max(sn,p.NetWETH)
  case 2:
   a.SplitPlans++; split=max(split,p.AmountOut);dn=max(dn,p.NetWETH)
  }
 }
 if single!=nil {a.BestSingleGross=single.String()}
 if split!=nil {a.BestSplitGross=split.String()}
 if single!=nil && single.Sign()>0 && split!=nil {
  d:=new(big.Int).Sub(split,single);a.GrossDelta=d.String()
  a.GrossDeltaBps=new(big.Int).Quo(new(big.Int).Mul(d,big.NewInt(10000)),single).String()
 }
 if sn!=nil {a.BestSingleNetWETH=sn.String()}
 if dn!=nil {a.BestSplitNetWETH=dn.String()}
 if sn!=nil && dn!=nil {a.NetDeltaWETH=new(big.Int).Sub(dn,sn).String()}
 return a
}
