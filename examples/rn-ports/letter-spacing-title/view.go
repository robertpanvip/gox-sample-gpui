// 字间距标题 —— 移植自 cavos-labs/cavos-mobile 的真实 RN 写法：
//   app/Investments.js:450-453 headline: { fontSize:24, fontWeight:'600', letterSpacing:1 }
//   app/Send.js:823-826 balanceLabel: { fontSize:12, letterSpacing:1, fontWeight:'500' }
// 全 App 共 27 处 letterSpacing。GX 三端此前只把 letter-spacing 放进属性白名单，
// measure 与绘制两端都不消费：布局宽度按无间距算、文字也挤在一起。
// 本样本用等宽字体 + 三行对照让字间距一眼可见：
//   - spacing 0：默认紧凑
//   - spacing 1：RN App 真实值（标题 tracking）
//   - spacing 8：夸张值便于核验
package main

import scene "github.com/robertpanvip/gox-core/runtime/scene"

 func SpacingLine(props scene.Props) *scene.Instance {
    label := scene.Get[string](props, "label")
    ls := scene.Get[string](props, "letter-spacing")
    l, sp := label(), ls()
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"column",Key:"flex-direction",},scene.Op{Code:scene.OpAttr,Arg:"14",Key:"margin-bottom",},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"12",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#94a3b8",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"4",Key:"margin-bottom",},scene.Op{Code:scene.OpDynChild,Slot:0,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"26",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#eab308",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"monospace",Key:"font-family",},scene.Op{Code:scene.OpDynAttr,Key:"letter-spacing",Slot:1,},scene.Op{Code:scene.OpChildText,Arg:"TOTAL 1234",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:2,}, func() any{ return l }, func() any{ return sp })
}

// Build_letter_spacing_title_view 三行对照，验证 letter-spacing 真实作用于 measure 与绘制。
 func Build_letter_spacing_title_view(handler scene.Handler) *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"#0f172a",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"30",Key:"padding-left",},scene.Op{Code:scene.OpAttr,Arg:"24",Key:"padding-top",},scene.Op{Code:scene.OpComp,Arg:"SpacingLine",Slot:0,},scene.Op{Code:scene.OpComp,Arg:"SpacingLine",Slot:1,},scene.Op{Code:scene.OpComp,Arg:"SpacingLine",Slot:2,},scene.Op{Code:scene.OpClose,},},N:3,}, func() any{ return SpacingLine(scene.Props{"label":"letter-spacing=0（默认紧凑）","letter-spacing":"0","handler":func() any{ return handler },}) }, func() any{ return SpacingLine(scene.Props{"label":"letter-spacing=1（RN 标题真实值）","letter-spacing":"1","handler":func() any{ return handler },}) }, func() any{ return SpacingLine(scene.Props{"label":"letter-spacing=8（夸张核验）","letter-spacing":"8","handler":func() any{ return handler },}) })
}
