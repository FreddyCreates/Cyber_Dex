export const runtime = 'nodejs';
export const dynamic = 'force-dynamic';
export async function GET(request, {params}) {
 const {path}=await params;
 if(!['quote','split','book'].includes(path))return Response.json({error:'Unknown endpoint'},{status:404});
 try {
  const origin=new URL(process.env.CYBER_BACKEND_URL||'http://127.0.0.1:8081');
  if(origin.username||origin.password||origin.search||origin.hash||origin.pathname!=='/'||!(origin.protocol==='https:'||(origin.protocol==='http:'&&['127.0.0.1','localhost','[::1]'].includes(origin.hostname))))throw Error('Unsafe origin');
  const target=new URL('/v1/'+path,origin);
  target.search=new URL(request.url).search;
  const key=process.env.CYBER_API_KEY;
  if(origin.protocol==='https:'&&!key)throw Error('Private API key required');
  const result=await fetch(target,{headers:{accept:'application/json',...(key?{'X-Cyber-Key':key}:{})},signal:AbortSignal.timeout(8000),redirect:'error',cache:'no-store'});
  if(!result.ok||!result.body)throw Error('Provider unavailable');
  const reader=result.body.getReader(),chunks=[];let size=0;
  try{for(;;){const {done,value}=await reader.read();if(done)break;size+=value.byteLength;if(size>65536)throw Error('Response exceeds limit');chunks.push(value);}}finally{await reader.cancel().catch(()=>{});}
  return Response.json(JSON.parse(Buffer.concat(chunks).toString('utf8')),{headers:{'cache-control':'no-store'}});
 }catch{return Response.json({error:'CYBER provider unavailable'},{status:503,headers:{'cache-control':'no-store'}});}
}
