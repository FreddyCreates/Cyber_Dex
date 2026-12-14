package main

import "testing"

func TestRouteAnalytics(t *testing.T) {
 p:=[]SplitPlan{
  {Legs:make([]SplitLeg,1),AmountOut:"2000",NetWETH:"-100"},
  {Legs:make([]SplitLeg,2),AmountOut:"2500",NetWETH:"-200"},
  {Legs:make([]SplitLeg,1),AmountOut:"1900",NetWETH:"-50"},
 }
 a:=summarizePlans(p)
 if a.SinglePlans!=2 || a.SplitPlans!=1 || a.GrossDelta!="500" || a.GrossDeltaBps!="2500" || a.NetDeltaWETH!="-150" {t.Fatalf("%+v",a)}
 a=summarizePlans(p[:1])
 if a.BestSplitGross!="" || a.GrossDelta!="" || a.NetDeltaWETH!="" {t.Fatalf("%+v",a)}
 a=summarizePlans([]SplitPlan{{Legs:make([]SplitLeg,1),AmountOut:"100"},{Legs:make([]SplitLeg,2),AmountOut:"90"}})
 if a.GrossDeltaBps!="-1000" {t.Fatalf("%+v",a)}
}
