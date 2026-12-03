// Todo 列表界面 —— 对齐 RN Todo（SudarshanGiri/todo-app）的完成项样式：
//   未完成项：普通文本
//   完成项：textDecorationLine:"line-through"（Web 标准 text-decoration:line-through）
// 这是三端 text-decoration 支持的对比样本：Web 浏览器原生，Skia/Rust 需自画删除线。
package main

import scene "github.com/robertpanvip/gox-core/runtime/scene"

// TodoRow 单行：对齐 RN 的 TouchableOpacity + Text，完成项加删除线。
// props: text, decoration ("line-through" / ""), color
 func TodoRow(props scene.Props) *scene.Instance {
    text := scene.Get[string](props, "text")
    decoration := scene.Get[string](props, "decoration")
    color := scene.Get[string](props, "color")

    t := text()
    d := decoration()
    c := color()
    if c == "" { c = "#222222" }

    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"300",Key:"width",},scene.Op{Code:scene.OpAttr,Arg:"44",Key:"height",},scene.Op{Code:scene.OpAttr,Arg:"12",Key:"padding",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"border-width",},scene.Op{Code:scene.OpAttr,Arg:"#dddddd",Key:"border-color",},scene.Op{Code:scene.OpDynAttr,Key:"text-decoration",Slot:0,},scene.Op{Code:scene.OpAttr,Arg:"#ffffff",Key:"bg",},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"16",Key:"font-size",},scene.Op{Code:scene.OpDynAttr,Key:"color",Slot:1,},scene.Op{Code:scene.OpDynChild,Slot:2,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:3,}, func() any{ return d }, func() any{ return c }, func() any{ return t })
}

// Build_todo_view 整页：标题 + 若干行（含完成项删除线）。
// 演示两行：一行未完成（buy milk）、一行完成（write tests，带删除线）。
 func Build_todo_view(handler scene.Handler) *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"#f7f7f7",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"center",Key:"align-items",},scene.Op{Code:scene.OpAttr,Arg:"center",Key:"justify-content",},scene.Op{Code:scene.OpAttr,Arg:"20",Key:"padding",},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"28",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"bold",Key:"font-weight",},scene.Op{Code:scene.OpAttr,Arg:"#333333",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"20",Key:"margin-bottom",},scene.Op{Code:scene.OpChildText,Arg:"Todo List",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpComp,Arg:"TodoRow",Slot:0,},scene.Op{Code:scene.OpComp,Arg:"TodoRow",Slot:1,},scene.Op{Code:scene.OpClose,},},N:2,}, func() any{ return TodoRow(scene.Props{"text":"buy milk","decoration":"","color":"#222222","handler":func() any{ return handler },}) }, func() any{ return TodoRow(scene.Props{"text":"write tests","decoration":"line-through","color":"#888888","handler":func() any{ return handler },}) })
}
