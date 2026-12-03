// 投资卡片入场动画 —— 移植自 cavos-labs/cavos-mobile 的
// app/Investments.js:312-322 mainCard：
//   transform: [
//     { translateY: slideAnim },  // Animated.Value 30 → 0
//     { scale: scaleAnim },       // Animated.Value 0.95 → 1
//   ]
// 页面加载时主投资卡片从下方 30px、缩放 0.95 滑入放大到最终位置。
// GX 三端此前只解析 transform 的 translate/scale 分量却在绘制端丢弃，
// 卡片不会位移/缩放。本样本用横向渐变 + 圆角 + 白边的卡片让仿射变换可见：
//   - 静止基准：scale(1)  translateY(0)   —— 卡片在预期位置、满尺寸；
//   - 入场起点：scale(.95) translateY(30) —— 卡片下移 30px 且略缩；
//   - 夸张对照：scale(.6)  translateY(14) —— 缩放/平移效果放大便于核验。
// transform 直接落在卡片叶节点自身（与 RN Animated.View 一致）。
package main

import scene "github.com/robertpanvip/gox-core/runtime/scene"

// EntryCard 投资卡片：单节点 + 不对称横向渐变，transform 作用于自身。
 func EntryCard(props scene.Props) *scene.Instance {
    tf := scene.Get[string](props, "transform")
    t := tf()
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"180",Key:"width",},scene.Op{Code:scene.OpAttr,Arg:"90",Key:"height",},scene.Op{Code:scene.OpAttr,Arg:"linear-gradient(90deg, #16a34a 0%, #7c3aed 100%)",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"14",Key:"border-radius",},scene.Op{Code:scene.OpAttr,Arg:"2",Key:"border-width",},scene.Op{Code:scene.OpAttr,Arg:"#ffffff",Key:"border-color",},scene.Op{Code:scene.OpDynAttr,Key:"transform",Slot:0,},scene.Op{Code:scene.OpClose,},},N:1,}, func() any{ return t })
}

// Build_transform_card_entry_view 三行对照，验证 translateY/scale 真实绘制生效。
 func Build_transform_card_entry_view(handler scene.Handler) *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"#0f172a",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"flex-start",Key:"align-items",},scene.Op{Code:scene.OpAttr,Arg:"40",Key:"padding-left",},scene.Op{Code:scene.OpAttr,Arg:"24",Key:"padding-top",},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"14",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#e2e8f0",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"8",Key:"margin-bottom",},scene.Op{Code:scene.OpChildText,Arg:"静止基准（scale=1, translateY=0）",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpComp,Arg:"EntryCard",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"14",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#94a3b8",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"56",Key:"margin-top",},scene.Op{Code:scene.OpAttr,Arg:"8",Key:"margin-bottom",},scene.Op{Code:scene.OpChildText,Arg:"入场起点（scale=0.95, translateY=30）",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpComp,Arg:"EntryCard",Slot:1,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"14",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#94a3b8",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"56",Key:"margin-top",},scene.Op{Code:scene.OpAttr,Arg:"8",Key:"margin-bottom",},scene.Op{Code:scene.OpChildText,Arg:"夸张对照（scale=0.6, translateY=14）",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpComp,Arg:"EntryCard",Slot:2,},scene.Op{Code:scene.OpClose,},},N:3,}, func() any{ return EntryCard(scene.Props{"transform":"translateY(0px) scale(1)","handler":func() any{ return handler },}) }, func() any{ return EntryCard(scene.Props{"transform":"translateY(30px) scale(0.95)","handler":func() any{ return handler },}) }, func() any{ return EntryCard(scene.Props{"transform":"translateY(14px) scale(0.6)","handler":func() any{ return handler },}) })
}
