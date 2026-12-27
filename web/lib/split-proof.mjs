// Read-only split comparison admission. No signing or execution authority.
// The provider must bind pool identities to the exact baseline block; a
// legacy provider can still supply validated single routes but never splits.
const TOKENS={WETH:"0xc02aaa39b223fe8d0a0e5c4f27ead9083c756cc2",USDC:"0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",DAI:"0x6b175474e89094c44da98b954eedeac495271d0f"};
const VENUES={"Uniswap V2":{router:"0x7a250d5630b4cf539739df2c5dacb4c659f2488d",factory:"0x5c69bee701ef814a2b6a3edd4b1652cb9cc5aa6f"},"Sushi V2":{router:"0xd9e1ce17f2641f24ae83637ab66a2cca9c378b9f",factory:"0xc0aee478e3658e2610c5f7a4a2e1777ce9e4f2ac"}};
const address=x=>typeof x==="string"&&/^0x[0-9a-f]{40}$/.test(x)&&x!=="0x"+"0".repeat(40);
const uint=x=>typeof x==="string"&&/^[1-9][0-9]{0,77}$/.test(x)&&BigInt(x)<(1n<<256n)?BigInt(x):null;
const count=(x,max)=>Number.isSafeInteger(x)&&x>=0&&x<=max;
const block=x=>typeof x==="string"&&/^0x[0-9a-fA-F]{64}$/.test(x);
function verifiedPools(proof,q,input,output){
 if(proof?.schema!=="cyber.v2.split-pool-proof.v1"||proof.status!=="verified-distinct"||proof.blockHash!==q.blockHash||!Array.isArray(proof.pools)||proof.pools.length!==2||proof.identityReads!==10)return null;
 const [token0,token1]=[TOKENS[input],TOKENS[output]].sort(),seen=new Set(),factories=new Set(),pairs=new Set();
 for(const p of proof.pools){
  const v=Object.hasOwn(VENUES,p?.venue)?VENUES[p.venue]:null;
  if(!v||seen.has(p.venue)||p.status!=="verified"||p.router!==v.router||p.factory!==v.factory||!address(p.pool)||[p.router,p.factory,token0,token1].includes(p.pool)||p.token0!==token0||p.token1!==token1||factories.has(p.factory)||pairs.has(p.pool))return null;
  seen.add(p.venue);factories.add(p.factory);pairs.add(p.pool);
 }
 return proof.pools.map(p=>({venue:p.venue,router:p.router,factory:p.factory,pool:p.pool,token0:p.token0,token1:p.token1}));
}
export function admitSplitSnapshot(raw,request,now=Math.floor(Date.now()/1000)){
 const {input,output,amount,slippageBps,gasPriceWei}=request??{},q=raw?.baseline,a=uint(amount),g=uint(gasPriceWei);
 if(!Object.hasOwn(TOKENS,input)||!Object.hasOwn(TOKENS,output)||input===output||a===null||g===null||!Number.isInteger(slippageBps)||slippageBps<1||slippageBps>100||!q||q.chainId!==1||q.input!==input||q.output!==output||q.amountIn!==amount||q.slippageBps!==slippageBps||!block(q.blockHash)||!/^0x(?:0|[1-9a-fA-F][0-9a-fA-F]{0,15})$/.test(q.block)||!Number.isSafeInteger(q.observedAt)||q.observedAt>now+5||q.expiresAt!==q.observedAt+20||now>=q.expiresAt||!count(raw.latencyMs,20000)||!count(raw.attemptedSplitReads,6)||!count(raw.failedSplitReads,6)||raw.failedSplitReads>raw.attemptedSplitReads||raw.executable!==false||raw.assumedGasPriceWei!==gasPriceWei||raw.gasSource!=="caller-assumption"||!Array.isArray(raw.plans)||raw.plans.length>7)throw Error("Invalid or expired split comparison");
 const pools=verifiedPools(raw.poolProof,q,input,output),plans=[];
 for(const p of raw.plans){
  if(!Array.isArray(p?.legs)||p.legs.length<1||p.legs.length>2)throw Error("Invalid comparison legs");
  if(p.legs.length===2&&!pools)continue; // no identity, no split; single comparison remains available
  const seen=new Set(),legs=[];let sumIn=0n,sumOut=0n,sumMin=0n;
  for(const l of p.legs){
   const v=Object.hasOwn(VENUES,l?.venue)?VENUES[l.venue]:null,i=uint(l?.amountIn),o=uint(l?.amountOut),m=uint(l?.minOut);
   if(!v||l.router!==v.router||seen.has(l.venue)||!Array.isArray(l.path)||l.path.length<2||l.path.length>3||l.path[0]!==TOKENS[input]||l.path.at(-1)!==TOKENS[output]||new Set(l.path).size!==l.path.length||l.path.some(x=>!Object.values(TOKENS).includes(x))||(p.legs.length===2&&l.path.length!==2)||i===null||o===null||m===null||m!==o*BigInt(10000-slippageBps)/10000n)throw Error("Invalid comparison route");
   seen.add(l.venue);sumIn+=i;sumOut+=o;sumMin+=m;legs.push({venue:l.venue,router:l.router,path:[...l.path],amountIn:l.amountIn,amountOut:l.amountOut,minOut:l.minOut});
  }
  const gas=p.legs.length===2?340000:150000+(p.legs[0].path.length-2)*65000;
  if(sumIn!==a||sumOut!==uint(p.amountOut)||sumMin!==uint(p.minOut)||p.estimatedGasUnits!==gas||uint(p.estimatedGasCostWei)!==g*BigInt(gas)||(output==="WETH"&&p.estimatedNetWeth!==(sumOut-g*BigInt(gas)).toString()))throw Error("Split comparison conservation failed");
  plans.push({legs,amountOut:p.amountOut,minOut:p.minOut,estimatedGasUnits:gas,estimatedGasCostWei:p.estimatedGasCostWei,...(output==="WETH"?{estimatedNetWeth:p.estimatedNetWeth}:{})});
 }
 if(!plans.some(p=>p.legs.length===1))throw Error("No validated single route");
 const singles=plans.filter(p=>p.legs.length===1),splits=plans.filter(p=>p.legs.length===2);
 const max=(rows,key)=>rows.reduce((a,p)=>p[key]===undefined?a:a===null||BigInt(p[key])>a?BigInt(p[key]):a,null);
 const a1=max(singles,"amountOut"),a2=max(splits,"amountOut"),n1=max(singles,"estimatedNetWeth"),n2=max(splits,"estimatedNetWeth");
 const analytics={singlePlans:singles.length,splitPlans:splits.length,bestSingleGross:a1.toString(),...(a2!==null?{bestSplitGross:a2.toString(),grossDelta:(a2-a1).toString(),grossDeltaBps:((a2-a1)*10000n/a1).toString()}:{}),...(n1!==null?{bestSingleNetWeth:n1.toString()}:{}),...(n1!==null&&n2!==null?{bestSplitNetWeth:n2.toString(),netDeltaWeth:(n2-n1).toString()}:{})};
 plans.sort((a,b)=>{const v=BigInt(a.estimatedNetWeth??a.amountOut),w=BigInt(b.estimatedNetWeth??b.amountOut);return v>w?-1:v<w?1:0;});
 return {baseline:{chainId:1,input,output,amountIn:amount,slippageBps,block:q.block,blockHash:q.blockHash,observedAt:q.observedAt,expiresAt:q.expiresAt},executable:false,assumedGasPriceWei:gasPriceWei,gasSource:"caller-assumption",ranking:output==="WETH"?"estimated-net-WETH; assumed gas price and gas units, excludes approvals":"gross-output; gas in ETH separate",latencyMs:raw.latencyMs,failedSplitReads:raw.failedSplitReads,attemptedSplitReads:raw.attemptedSplitReads,plans,analytics,poolEvidence:{status:pools?"verified-distinct":"unavailable",pools:pools??[],blockHash:q.blockHash}};
}
