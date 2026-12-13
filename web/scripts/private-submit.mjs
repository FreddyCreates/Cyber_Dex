// Owner-operated private relay. Accepts a pre-signed swap, never wallet secrets.
import {readFileSync} from 'node:fs';
import {Transaction, Interface, JsonRpcProvider, getAddress} from 'ethers';
const routers=new Set(['0x7a250d5630b4cf539739df2c5dacb4c659f2488d','0xd9e1ce17f2641f24ae83637ab66a2cca9c378b9f']);
const tokens=new Set(['0xc02aaa39b223fe8d0a0e5c4f27ead9083c756cc2','0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48','0x6b175474e89094c44da98b954eedeac495271d0f']);
const iface=new Interface(['function swapExactTokensForTokens(uint256 amountIn,uint256 amountOutMin,address[] path,address to,uint256 deadline) returns(uint256[])']);
async function main(){
 const path=process.argv[2];if(!path)throw Error('Supply owner-signed raw transaction file');
 const raw=readFileSync(path,'utf8').trim();if(!/^0x[0-9a-fA-F]{2,16000}$/.test(raw))throw Error('Invalid raw transaction');
 const tx=Transaction.from(raw);if(!tx.isSigned()||tx.chainId!==1n||!tx.to||!routers.has(tx.to.toLowerCase())||tx.value!==0n||tx.type!==2||!tx.hash||!tx.from)throw Error('Unsupported signed transaction');
 const parsed=iface.parseTransaction({data:tx.data,value:tx.value});if(!parsed||parsed.name!=='swapExactTokensForTokens')throw Error('Only exact-in swaps supported');
 const [amount,min,route,to,deadline]=parsed.args,now=BigInt(Math.floor(Date.now()/1000)),p=route.map(x=>x.toLowerCase());
 if(amount<=0n||min<=0n||p.length<2||p.length>3||new Set(p).size!==p.length||p.some(x=>!tokens.has(x))||getAddress(to)!==getAddress(tx.from)||deadline<=now||deadline>now+180n)throw Error('Unsafe swap parameters');
 if(tx.gasLimit>500000n||tx.maxFeePerGas===null||tx.maxPriorityFeePerGas===null||tx.maxFeePerGas>200000000000n||tx.maxPriorityFeePerGas>5000000000n)throw Error('Gas outside relay caps');
 if(process.env.CYBER_CONFIRM_PRIVATE_HASH!==tx.hash)throw Error('Review transaction hash and explicitly authorize via CYBER_CONFIRM_PRIVATE_HASH');
 const rpc=process.env.ETH_RPC_URL;if(!rpc||new URL(rpc).protocol!=='https:')throw Error('Trusted HTTPS read RPC required');
 const provider=new JsonRpcProvider(rpc);if((await provider.getNetwork()).chainId!==1n)throw Error('Read RPC network mismatch');
 const prior=await provider.getTransactionReceipt(tx.hash);if(prior){console.log(JSON.stringify({hash:tx.hash,state:prior.status===1?'mined':'failed',block:prior.blockNumber}));return;}
 // Only read/simulate through the configured RPC; never broadcast there. Simulation exposes calldata to that RPC.
 await provider.call({from:tx.from,to:tx.to,data:tx.data,value:tx.value,gasLimit:tx.gasLimit});
 if(BigInt(Math.floor(Date.now()/1000))>=deadline)throw Error('Deadline passed');
 try{const res=await fetch('https://rpc.flashbots.net/fast',{method:'POST',redirect:'error',signal:AbortSignal.timeout(12000),headers:{'Content-Type':'application/json'},body:JSON.stringify({jsonrpc:'2.0',id:1,method:'eth_sendRawTransaction',params:[raw]})});const b=await res.json();if(!res.ok||b.error||b.result?.toLowerCase()!==tx.hash.toLowerCase())throw Error('Unconfirmed relay response');console.log(JSON.stringify({hash:tx.hash,state:'private-relay-accepted-not-mined',publicFallback:false}));}catch{console.log(JSON.stringify({hash:tx.hash,state:'submission-unknown',publicFallback:false,instruction:'Reconcile the original hash; do not replace automatically'}));process.exitCode=2;}
}
main().catch(e=>{console.error(e.message);process.exitCode=1;});
