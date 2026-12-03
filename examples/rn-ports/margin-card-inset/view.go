// 卡片横向内缩 —— 移植自 cavos-labs/cavos-mobile 的真实 RN 写法：
//   app/Investments.js:437 scrollView: { flex:1, marginHorizontal: moderateScale(10) }
//   app/Send.js:955 summaryDivider: { height:1, marginVertical: verticalScale(12) }
// 全 App 共 14 处 marginHorizontal/marginVertical。GX 三端此前只支持逐边 margin，
// RN 的横/纵简写被静默忽略，导致 scrollView 贴边、分割线无上下间距。
// 本样本用深底 + 亮色卡片让 margin 生效前后一眼可见：
//   - 无 margin：卡片贴左边界（x=0）
//   - margin-horizontal=20：卡片左右各内缩 20（x=20）
//   - margin-vertical=16 的堆叠：两张卡片之间出现 16px 间隔
package main

import scene "github.com/robertpanvip/gox-core/runtime/scene"

// InsetRow 一行对照：左侧标签 + 带指定 margin 的亮色卡片。
 func InsetRow(props scene.Props) *scene.Instance {
    label := scene.Get[string](props, "label")
    mg := scene.Get[string](props, "margin-horizontal")
    mv := scene.Get[string](props, "margin-vertical")
    l, mh, mrr := label(), mg(), mv()
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"column",Key:"flex-direction",},scene.Op{Code:scene.OpAttr,Arg:"320",Key:"width",},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"13",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#cbd5e1",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"6",Key:"margin-bottom",},scene.Op{Code:scene.OpDynChild,Slot:0,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"320",Key:"width",},scene.Op{Code:scene.OpAttr,Arg:"52",Key:"height",},scene.Op{Code:scene.OpAttr,Arg:"#1e293b",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"flex-start",Key:"align-items",},scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"280",Key:"width",},scene.Op{Code:scene.OpAttr,Arg:"52",Key:"height",},scene.Op{Code:scene.OpAttr,Arg:"linear-gradient(90deg, #f59e0b 0%, #ec4899 100%)",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"10",Key:"border-radius",},scene.Op{Code:scene.OpDynAttr,Key:"margin-horizontal",Slot:1,},scene.Op{Code:scene.OpDynAttr,Key:"margin-vertical",Slot:2,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:3,}, func() any{ return l }, func() any{ return mh }, func() any{ return mrr })
}

// Build_margin_card_inset_view 三组对照，验证 margin 横/纵简写真实参与布局。
 func Build_margin_card_inset_view(handler scene.Handler) *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"#0f172a",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"24",Key:"padding-left",},scene.Op{Code:scene.OpAttr,Arg:"20",Key:"padding-top",},scene.Op{Code:scene.OpComp,Arg:"InsetRow",Slot:0,},scene.Op{Code:scene.OpComp,Arg:"InsetRow",Slot:1,},scene.Op{Code:scene.OpComp,Arg:"InsetRow",Slot:2,},scene.Op{Code:scene.OpClose,},},N:3,}, func() any{ return InsetRow(scene.Props{"label":"无 margin（卡片贴边）","margin-horizontal":"0","margin-vertical":"0","handler":func() any{ return handler },}) }, func() any{ return InsetRow(scene.Props{"label":"margin-horizontal=20（左右内缩）","margin-horizontal":"20","margin-vertical":"0","handler":func() any{ return handler },}) }, func() any{ return InsetRow(scene.Props{"label":"margin-horizontal=20 + margin-vertical=16","margin-horizontal":"20","margin-vertical":"16","handler":func() any{ return handler },}) })
}
