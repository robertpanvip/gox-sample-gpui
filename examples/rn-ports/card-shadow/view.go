// 卡片阴影界面 —— 移植自 EleTeam/Shop-React-Native 的 sortTypeCell / shadowLine：
//   shadowColor: 'gray',
//   shadowOffset: {x:1.5, y:1},
//   shadowOpacity: 0.5,
// 这是 RN iOS 阴影的标准拆分写法（该 app 用 5+ 处）。GX 三端原先只认统一
// box-shadow 字符串，拆分写法全部被忽略 → 桌面端卡片没有阴影（三端不一致）。
// GX 静态 prop 只传字符串，offset 扁平化为 shadow-offset-x / shadow-offset-y。
package main

import scene "github.com/robertpanvip/gox-core/runtime/scene"

// ShadowCard 带拆分阴影的卡片：对齐 RN sortTypeCell 样式。
 func ShadowCard(props scene.Props) *scene.Instance {
    label := scene.Get[string](props, "label")
    l := label()
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"300",Key:"width",},scene.Op{Code:scene.OpAttr,Arg:"72",Key:"height",},scene.Op{Code:scene.OpAttr,Arg:"#ffffff",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"10",Key:"border-radius",},scene.Op{Code:scene.OpAttr,Arg:"18",Key:"padding-left",},scene.Op{Code:scene.OpAttr,Arg:"16",Key:"padding-top",},scene.Op{Code:scene.OpAttr,Arg:"gray",Key:"shadow-color",},scene.Op{Code:scene.OpAttr,Arg:"1.5",Key:"shadow-offset-x",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"shadow-offset-y",},scene.Op{Code:scene.OpAttr,Arg:"0.5",Key:"shadow-opacity",},scene.Op{Code:scene.OpAttr,Arg:"3",Key:"shadow-radius",},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"18",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#333333",Key:"color",},scene.Op{Code:scene.OpDynChild,Slot:0,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:1,}, func() any{ return l })
}

// Build_card_shadow_view 三张阴影卡片 + 一张对照（统一 box-shadow）。
 func Build_card_shadow_view(handler scene.Handler) *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"#eef1f5",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"center",Key:"align-items",},scene.Op{Code:scene.OpAttr,Arg:"24",Key:"padding-top",},scene.Op{Code:scene.OpComp,Arg:"ShadowCard",Slot:0,},scene.Op{Code:scene.OpComp,Arg:"ShadowCard",Slot:1,},scene.Op{Code:scene.OpComp,Arg:"ShadowCard",Slot:2,},scene.Op{Code:scene.OpClose,},},N:3,}, func() any{ return ShadowCard(scene.Props{"label":"商品卡片 A","handler":func() any{ return handler },}) }, func() any{ return ShadowCard(scene.Props{"label":"商品卡片 B","handler":func() any{ return handler },}) }, func() any{ return ShadowCard(scene.Props{"label":"商品卡片 C","handler":func() any{ return handler },}) })
}
