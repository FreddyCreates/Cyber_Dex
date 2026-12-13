// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;
interface IERC20 {function balanceOf(address) external view returns(uint256);}
interface IV2Router {function swapExactTokensForTokens(uint256,uint256,address[] calldata,address,uint256) external returns(uint256[] memory);}
/// @notice Optional immutable exact-in executor. Not deployed or audited.
contract CyberRouter {
    address public immutable routerA;
    address public immutable routerB;
    address public immutable tokenA;
    address public immutable tokenB;
    address public immutable tokenC;
    uint256 private lock=1;
    error Invalid(); error TransferFailed();
    event Swap(address indexed owner,address indexed router,address indexed tokenIn,address tokenOut,uint256 amountIn,uint256 amountOut);
    constructor(address a,address b,address x,address y,address z){
        if(a==b||x==y||x==z||y==z||a.code.length==0||b.code.length==0||x.code.length==0||y.code.length==0||z.code.length==0)revert Invalid();
        routerA=a;routerB=b;tokenA=x;tokenB=y;tokenC=z;
    }
    function supported(address a) public view returns(bool){return a==tokenA||a==tokenB||a==tokenC;}
    function tokenCall(address token,bytes memory data) private {
        (bool ok,bytes memory result)=token.call(data);
        if(!ok||(result.length!=0&&(result.length!=32||!abi.decode(result,(bool)))))revert TransferFailed();
    }
    function swap(address router,uint256 amountIn,uint256 minOut,address[] calldata path,uint256 deadline) external returns(uint256 out){
        if(lock!=1|| (router!=routerA&&router!=routerB)||amountIn==0||minOut==0||deadline<block.timestamp||deadline>block.timestamp+300||path.length<2||path.length>3)revert Invalid();
        lock=2;
        for(uint256 i;i<path.length;i++){if(!supported(path[i]))revert Invalid();for(uint256 j;j<i;j++){if(path[i]==path[j])revert Invalid();}}
        address input=path[0];address output=path[path.length-1];
        uint256 beforeIn=IERC20(input).balanceOf(address(this));
        uint256 beforeOut=IERC20(output).balanceOf(msg.sender);
        tokenCall(input,abi.encodeWithSignature("transferFrom(address,address,uint256)",msg.sender,address(this),amountIn));
        if(IERC20(input).balanceOf(address(this))!=beforeIn+amountIn)revert Invalid();
        tokenCall(input,abi.encodeWithSignature("approve(address,uint256)",router,0));
        tokenCall(input,abi.encodeWithSignature("approve(address,uint256)",router,amountIn));
        IV2Router(router).swapExactTokensForTokens(amountIn,minOut,path,msg.sender,deadline);
        tokenCall(input,abi.encodeWithSignature("approve(address,uint256)",router,0));
        if(IERC20(input).balanceOf(address(this))!=beforeIn)revert Invalid();
        out=IERC20(output).balanceOf(msg.sender)-beforeOut;
        if(out<minOut)revert Invalid();
        emit Swap(msg.sender,router,input,output,amountIn,out);lock=1;
    }
    struct Leg {address router;uint256 amountIn;uint256 minOut;}
    event SplitSwap(address indexed owner,address indexed tokenIn,address indexed tokenOut,uint256 amountIn,uint256 amountOut);
    /// @notice Atomic two-venue direct split; no partial success or arbitrary calldata.
    function splitSwap(Leg[2] calldata legs,address input,address output,uint256 minTotal,uint256 deadline) external returns(uint256 out){
        if(lock!=1||!supported(input)||!supported(output)||input==output||minTotal==0||deadline<block.timestamp||deadline>block.timestamp+300)revert Invalid();
        if(legs[0].router==legs[1].router)revert Invalid();
        lock=2;
        uint256 total=legs[0].amountIn+legs[1].amountIn;
        uint256 beforeIn=IERC20(input).balanceOf(address(this));
        uint256 beforeOut=IERC20(output).balanceOf(msg.sender);
        tokenCall(input,abi.encodeWithSignature("transferFrom(address,address,uint256)",msg.sender,address(this),total));
        if(IERC20(input).balanceOf(address(this))!=beforeIn+total)revert Invalid();
        address[] memory path=new address[](2);path[0]=input;path[1]=output;
        for(uint256 i;i<2;i++){
            Leg calldata l=legs[i];
            if((l.router!=routerA&&l.router!=routerB)||l.amountIn==0||l.minOut==0)revert Invalid();
            uint256 beforeLeg=IERC20(output).balanceOf(msg.sender);
            tokenCall(input,abi.encodeWithSignature("approve(address,uint256)",l.router,0));
            tokenCall(input,abi.encodeWithSignature("approve(address,uint256)",l.router,l.amountIn));
            IV2Router(l.router).swapExactTokensForTokens(l.amountIn,l.minOut,path,msg.sender,deadline);
            tokenCall(input,abi.encodeWithSignature("approve(address,uint256)",l.router,0));
            if(IERC20(output).balanceOf(msg.sender)-beforeLeg<l.minOut)revert Invalid();
        }
        if(IERC20(input).balanceOf(address(this))!=beforeIn)revert Invalid();
        out=IERC20(output).balanceOf(msg.sender)-beforeOut;
        if(out<minTotal)revert Invalid();
        emit SplitSwap(msg.sender,input,output,total,out);lock=1;
    }
}
