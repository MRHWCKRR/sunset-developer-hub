import AppKit
import CoreGraphics
import ImageIO
import UniformTypeIdentifiers

let n = 1024
let cs = CGColorSpace(name: CGColorSpace.sRGB)!
let ctx = CGContext(data: nil, width: n, height: n, bitsPerComponent: 8, bytesPerRow: n*4, space: cs, bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)!
func color(_ r:CGFloat,_ g:CGFloat,_ b:CGFloat,_ a:CGFloat = 1)->CGColor { CGColor(srgbRed:r,green:g,blue:b,alpha:a) }
let tile=CGPath(roundedRect:CGRect(x:100,y:100,width:824,height:824),cornerWidth:184,cornerHeight:184,transform:nil)
ctx.saveGState();ctx.setShadow(offset:CGSize(width:0,height:-14),blur:38,color:color(0,0,0,0.34));ctx.setFillColor(color(0.11,0.12,0.15));ctx.addPath(tile);ctx.fillPath();ctx.restoreGState()
ctx.saveGState();ctx.addPath(tile);ctx.clip()
let gradient=CGGradient(colorsSpace:cs,colors:[color(0.15,0.16,0.20),color(0.055,0.065,0.085)] as CFArray,locations:[0,1])!
ctx.drawLinearGradient(gradient,start:CGPoint(x:100,y:920),end:CGPoint(x:920,y:100),options:[])
let sun=CGGradient(colorsSpace:cs,colors:[color(1,0.78,0.43),color(1,0.37,0.24)] as CFArray,locations:[0,1])!
ctx.saveGState();ctx.addEllipse(in:CGRect(x:293,y:332,width:438,height:438));ctx.clip();ctx.drawLinearGradient(sun,start:CGPoint(x:512,y:770),end:CGPoint(x:512,y:320),options:[]);ctx.restoreGState()
ctx.setFillColor(color(0.086,0.095,0.12));ctx.fill(CGRect(x:205,y:100,width:614,height:415))
// Horizon + two instrument-like lines.
ctx.setStrokeColor(color(1,0.62,0.38));ctx.setLineWidth(18);ctx.setLineCap(.round)
ctx.move(to:CGPoint(x:247,y:512));ctx.addLine(to:CGPoint(x:777,y:512));ctx.strokePath()
ctx.setStrokeColor(color(0.68,0.40,0.29));ctx.setLineWidth(12);ctx.move(to:CGPoint(x:320,y:455));ctx.addLine(to:CGPoint(x:704,y:455));ctx.strokePath()
ctx.setStrokeColor(color(0.39,0.33,0.33));ctx.setLineWidth(10);ctx.move(to:CGPoint(x:405,y:405));ctx.addLine(to:CGPoint(x:619,y:405));ctx.strokePath()
ctx.setStrokeColor(color(0.88,0.89,0.92));ctx.setLineWidth(24);ctx.move(to:CGPoint(x:310,y:322));ctx.addLine(to:CGPoint(x:370,y:277));ctx.addLine(to:CGPoint(x:310,y:232));ctx.strokePath()
ctx.move(to:CGPoint(x:425,y:231));ctx.addLine(to:CGPoint(x:690,y:231));ctx.strokePath()
ctx.restoreGState()
let out=URL(fileURLWithPath:CommandLine.arguments[1]);let dst=CGImageDestinationCreateWithURL(out as CFURL,UTType.png.identifier as CFString,1,nil)!
CGImageDestinationAddImage(dst,ctx.makeImage()!,nil);guard CGImageDestinationFinalize(dst) else { fatalError("Could not write icon") }
