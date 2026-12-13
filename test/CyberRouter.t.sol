// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;
import "../contracts/CyberRouter.sol";
contract TestToken {
 mapping(address=>uint256) public balanceOf;mapping(address=>mapping(address=>uint256)) public allowance;
 function mint(address to,uint256 n) external {balanceOf[to]+=n;}
 function approve(address s,uint256 n) external returns(bool){allowance[msg.sender][s]=n;return true;}
 function transferFrom(address a,address b,uint256 n) external returns(bool){allowance[a][msg.sender]-=n;balanceOf[a]-=n;balanceOf[b]+=n;return true;}
}
contract TestVenue {
 function swapExactTokensForTokens(uint256 n,uint256,address[] calldata p,address to,uint256) external returns(uint256[] memory amounts){TestToken(p[0]).transferFrom(msg.sender,address(this),n);TestToken(p[p.length-1]).mint(to,n*2);amounts=new uint256[](p.length);amounts[0]=n;amounts[p.length-1]=n*2;}
}
contract CyberRouterTest {
 TestToken a;TestToken b;TestToken c;TestVenue v;TestVenue w;CyberRouter r;
 function setUp() public {a=new TestToken();b=new TestToken();c=new TestToken();v=new TestVenue();w=new TestVenue();r=new CyberRouter(address(v),address(w),address(a),address(b),address(c));a.mint(address(this),100);a.approve(address(r),100);}
 function path() internal view returns(address[] memory p){p=new address[](2);p[0]=address(a);p[1]=address(b);}
 function testExactSwap() public {require(r.swap(address(v),10,19,path(),block.timestamp+60)==20);require(a.balanceOf(address(this))==90);require(b.balanceOf(address(this))==20);require(a.allowance(address(r),address(v))==0);require(a.balanceOf(address(r))==0);}
 function testMinimumReverts() public {(bool ok,)=address(r).call(abi.encodeCall(r.swap,(address(v),10,21,path(),block.timestamp+60)));require(!ok);require(a.balanceOf(address(this))==100);}
 function testUnapprovedVenueReverts() public {(bool ok,)=address(r).call(abi.encodeCall(r.swap,(address(this),10,1,path(),block.timestamp+60)));require(!ok);}
 function legs() internal view returns(CyberRouter.Leg[2] memory l){l[0]=CyberRouter.Leg(address(v),4,7);l[1]=CyberRouter.Leg(address(w),6,11);}
 function testAtomicSplit() public {require(r.splitSwap(legs(),address(a),address(b),19,block.timestamp+60)==20);require(a.balanceOf(address(this))==90);require(b.balanceOf(address(this))==20);require(a.allowance(address(r),address(v))==0);require(a.allowance(address(r),address(w))==0);require(a.balanceOf(address(r))==0);}
 function testSplitSecondLegRevertsAll() public {CyberRouter.Leg[2] memory l=legs();l[1].minOut=13;(bool ok,)=address(r).call(abi.encodeCall(r.splitSwap,(l,address(a),address(b),19,block.timestamp+60)));require(!ok);require(a.balanceOf(address(this))==100);require(b.balanceOf(address(this))==0);require(a.balanceOf(address(v))==0);}
 function testSplitDuplicateVenueRejected() public {CyberRouter.Leg[2] memory l=legs();l[1].router=address(v);(bool ok,)=address(r).call(abi.encodeCall(r.splitSwap,(l,address(a),address(b),19,block.timestamp+60)));require(!ok);}
}
