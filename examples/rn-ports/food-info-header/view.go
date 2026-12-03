// 食物详情页头部 —— 移植自 EleTeam/Shop-React-Native 的 FoodInfo.js / FoodAllIngredient.js：
//   headerSection: { backgroundColor:'white', paddingHorizontal:15, flex:1 }
//   nutritionHeader:{ flexDirection:'row', paddingVertical:15, alignItems:'center' }
//   nutritionItem:  { paddingHorizontal:15 } （逐边拆解等价写法 padding-left/right）
// paddingHorizontal/paddingVertical 是 RN 标准简写（该 app 用 8 处）。GX 三端
// 原先既不认 RN 简写，也不认逐边 padding-left/right/top/bottom（只有 padding 简写），
// 导致这些内边距全部静默失效 → 桌面端/WEB 端文字贴边（三端不一致）。
package main

import scene "github.com/robertpanvip/gox-core/runtime/scene"

// HeaderSection 对齐 RN headerSection：paddingHorizontal:15 + flex:1。
 func HeaderSection(props scene.Props) *scene.Instance {
    title := scene.Get[string](props, "title")
    t := title()
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"340",Key:"width",},scene.Op{Code:scene.OpAttr,Arg:"#ffffff",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"15",Key:"padding-horizontal",},scene.Op{Code:scene.OpAttr,Arg:"0.5",Key:"border-bottom-width",},scene.Op{Code:scene.OpAttr,Arg:"#cccccc",Key:"border-bottom-color",},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"22",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#333333",Key:"color",},scene.Op{Code:scene.OpDynChild,Slot:0,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:1,}, func() any{ return t })
}

// NutritionHeader 对齐 RN nutritionHeader：paddingVertical:15 + alignItems:center。
 func NutritionHeader(props scene.Props) *scene.Instance {
    label := scene.Get[string](props, "label")
    l := label()
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"340",Key:"width",},scene.Op{Code:scene.OpAttr,Arg:"row",Key:"flex-direction",},scene.Op{Code:scene.OpAttr,Arg:"15",Key:"padding-vertical",},scene.Op{Code:scene.OpAttr,Arg:"15",Key:"padding-left",},scene.Op{Code:scene.OpAttr,Arg:"15",Key:"padding-right",},scene.Op{Code:scene.OpAttr,Arg:"center",Key:"align-items",},scene.Op{Code:scene.OpAttr,Arg:"#f8f9fa",Key:"bg",},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"14",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#666666",Key:"color",},scene.Op{Code:scene.OpDynChild,Slot:0,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:1,}, func() any{ return l })
}

// Build_food_info_header_view 食物详情头部 + 营养表头，验证 RN 简写与逐边 padding。
 func Build_food_info_header_view(handler scene.Handler) *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"#eef1f5",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"center",Key:"align-items",},scene.Op{Code:scene.OpAttr,Arg:"20",Key:"padding-top",},scene.Op{Code:scene.OpComp,Arg:"HeaderSection",Slot:0,},scene.Op{Code:scene.OpComp,Arg:"NutritionHeader",Slot:1,},scene.Op{Code:scene.OpClose,},},N:2,}, func() any{ return HeaderSection(scene.Props{"title":"鸡胸肉","handler":func() any{ return handler },}) }, func() any{ return NutritionHeader(scene.Props{"label":"营养成分 / 每100克","handler":func() any{ return handler },}) })
}
