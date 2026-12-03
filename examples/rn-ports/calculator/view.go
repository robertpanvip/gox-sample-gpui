// Calculator 界面 —— 移植自 React Native Windows 官方示例 App.tsx 的 render()。
// 布局属性逐项对齐 RN StyleSheet：
//   container: {flex:1, backgroundColor:'#dddddd'}
//   textRow:   {padding:5, alignItems:'flex-end'}
//   text:      {padding:5, fontSize:36}
//   buttonRow: {flex:1, flexDirection:'row'}
//   button:    {flex:1, justifyContent:'center', alignItems:'center',
//               backgroundColor:'#eeeeee', borderWidth:1, borderColor:'#dddddd'}
//   buttonText:{fontSize:18}
// 数字键额外 buttonNumeric: {backgroundColor:'#fcfcfc'}。
//
// GX 书写约定：组件名大写开头（<CalcButton/>），原生标签小写（<div/>）。
package main

import scene "github.com/robertpanvip/gox-core/runtime/scene"

// is_numeric_name 对齐 RN !isNaN(Number(name))：纯数字按钮名。
func is_numeric_name(s string) bool {
    if s == "" { return false }
    for _, r := range s {
        if r < '0' || r > '9' { return false }
    }
    return true
}

// CalcButton 对齐 RN class CalcButton：TouchableHighlight(样式 button + 数字键变体) + Text。
// onPress 回调经 props.onPress 回传按钮名（GX 用 scene.Handler 事件包装）。
 func CalcButton(props scene.Props) *scene.Instance {
    label := scene.Get[string](props, "label")
    on_press := scene.Get[scene.Handler](props, "onPress")
    bg := "#eeeeee"
    if is_numeric_name(label()) {
        bg = "#fcfcfc"
    }
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"center",Key:"justify-content",},scene.Op{Code:scene.OpAttr,Arg:"center",Key:"align-items",},scene.Op{Code:scene.OpDynAttr,Key:"bg",Slot:0,},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"border-width",},scene.Op{Code:scene.OpAttr,Arg:"#dddddd",Key:"border-color",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:1,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"18",Key:"font-size",},scene.Op{Code:scene.OpDynChild,Slot:2,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:3,}, func() any{ return bg }, func() any{ return on_press }, func() any{ return label() })
}

// build_calc_view 构建与 RN render() 一一对应的场景树。
// display: 当前显示文本；on_press: 按钮回调（由调用方包成 scene.Handler）。
 func Build_calc_view(display string, on_press scene.Handler) *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"column",Key:"flex-direction",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"#dddddd",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"640",Key:"height",},scene.Op{Code:scene.OpAttr,Arg:"400",Key:"width",},scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"5",Key:"padding",},scene.Op{Code:scene.OpAttr,Arg:"flex-end",Key:"align-items",},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"5",Key:"padding",},scene.Op{Code:scene.OpAttr,Arg:"36",Key:"font-size",},scene.Op{Code:scene.OpDynChild,Slot:0,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"row",Key:"flex-direction",},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:1,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:2,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:3,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:4,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"row",Key:"flex-direction",},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:5,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:6,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:7,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:8,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"row",Key:"flex-direction",},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:9,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:10,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:11,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:12,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"row",Key:"flex-direction",},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:13,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:14,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:15,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:16,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"row",Key:"flex-direction",},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:17,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:18,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:19,},scene.Op{Code:scene.OpComp,Arg:"CalcButton",Slot:20,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:21,}, func() any{ return display }, func() any{ return CalcButton(scene.Props{"label":"CE","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"C","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"⌫","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"÷","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"7","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"8","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"9","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"×","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"4","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"5","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"6","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"−","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"1","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"2","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"3","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"+","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"±","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"0","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":".","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(scene.Props{"label":"=","onPress":func() any{ return on_press },}) })
}
