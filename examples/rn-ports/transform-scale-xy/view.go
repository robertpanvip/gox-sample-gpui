// 卡片非等比缩放 —— 移植自 RN transform:[{scaleX:x},{scaleY:y}] 的常见写法
// （卡片压扁/拉伸动画、水平镜像 scaleX:-1，常见于 Shop-React-Native /
// cavos-mobile 的活动卡片与图表条）。
// GX 三端此前只解析等比 scale()，scaleX/scaleY 被完全忽略（sx=sy=1），
// Web 靠 CSS 透传天然支持，Skia/Rust 绘制端则丢弃非等比缩放。
// 本样本用横向渐变 + 白边卡片让非等比缩放可见：
//   - 静止基准：无 transform       —— 卡片 180x90 满尺寸；
//   - 横向拉伸：scaleX(1.6)         —— 宽 180→288，高不变；
//   - 纵向压扁：scaleY(0.4)         —— 高 90→36，宽不变；
//   - 双向+镜像：scaleX(-1.2) scaleY(0.7) —— 水平翻转并压扁。
// transform 直接落在卡片叶节点自身（与 RN Animated.View 一致）。
package main

import scene "github.com/robertpanvip/gox-core/runtime/scene"

// SquashCard 卡片：单节点 + 不对称横向渐变，非等比 transform 作用于自身。
 func SquashCard(props scene.Props) *scene.Instance {
    tf := scene.Get[string](props, "transform")
    t := tf()
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"180",Key:"width",},scene.Op{Code:scene.OpAttr,Arg:"90",Key:"height",},scene.Op{Code:scene.OpAttr,Arg:"linear-gradient(90deg, #f43f5e 0%, #7c3aed 100%)",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"14",Key:"border-radius",},scene.Op{Code:scene.OpAttr,Arg:"2",Key:"border-width",},scene.Op{Code:scene.OpAttr,Arg:"#ffffff",Key:"border-color",},scene.Op{Code:scene.OpDynAttr,Key:"transform",Slot:0,},scene.Op{Code:scene.OpClose,},},N:1,}, func() any{ return t })
}

// Build_transform_scale_xy_view 四行对照，验证 scaleX/scaleY 真实绘制生效。
 func Build_transform_scale_xy_view(handler scene.Handler) *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"#0f172a",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"flex-start",Key:"align-items",},scene.Op{Code:scene.OpAttr,Arg:"40",Key:"padding-left",},scene.Op{Code:scene.OpAttr,Arg:"24",Key:"padding-top",},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"14",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#e2e8f0",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"8",Key:"margin-bottom",},scene.Op{Code:scene.OpChildText,Arg:"静止基准（无 transform）",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpComp,Arg:"SquashCard",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"14",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#94a3b8",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"56",Key:"margin-top",},scene.Op{Code:scene.OpAttr,Arg:"8",Key:"margin-bottom",},scene.Op{Code:scene.OpChildText,Arg:"横向拉伸（scaleX=1.6）",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpComp,Arg:"SquashCard",Slot:1,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"14",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#94a3b8",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"56",Key:"margin-top",},scene.Op{Code:scene.OpAttr,Arg:"8",Key:"margin-bottom",},scene.Op{Code:scene.OpChildText,Arg:"纵向压扁（scaleY=0.4）",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpComp,Arg:"SquashCard",Slot:2,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"14",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#94a3b8",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"56",Key:"margin-top",},scene.Op{Code:scene.OpAttr,Arg:"8",Key:"margin-bottom",},scene.Op{Code:scene.OpChildText,Arg:"双向+镜像（scaleX=-1.2, scaleY=0.7）",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpComp,Arg:"SquashCard",Slot:3,},scene.Op{Code:scene.OpClose,},},N:4,}, func() any{ return SquashCard(scene.Props{"transform":"scaleX(1) scaleY(1)","handler":func() any{ return handler },}) }, func() any{ return SquashCard(scene.Props{"transform":"scaleX(1.6)","handler":func() any{ return handler },}) }, func() any{ return SquashCard(scene.Props{"transform":"scaleY(0.4)","handler":func() any{ return handler },}) }, func() any{ return SquashCard(scene.Props{"transform":"scaleX(-1.2) scaleY(0.7)","handler":func() any{ return handler },}) })
}
