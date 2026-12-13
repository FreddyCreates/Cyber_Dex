const backend=process.env.CYBER_BACKEND_URL||'http://127.0.0.1:8081';
export default {poweredByHeader:false,async rewrites(){return [{source:'/api/cyber/:path*',destination:backend+'/v1/:path*'}]}};
