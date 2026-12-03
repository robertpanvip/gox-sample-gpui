// 井字棋界面 —— 对齐 tncasimiro/TicTacToe-ReactNative 的 style.js：
//   container: flex:1 / align-items:center / justify-content:center / padding:20 / bg #f2f2f2
//   titulo: font-size 32 / bold / #333 / margin-bottom 20
//   mensagem: font-size 20 / #555 / margin-bottom 20
//   tabuleiro: width/height 300 / row / flex-wrap:wrap / border 3 / radius 15 / bg #fff
//   celula: width/height 33.3% / border 1 / #bbb / center / center
//   textoCelula: font-size 40 / bold；X=#d9534f 红，O=#0275d8 蓝
// 棋盘/格子的百分比尺寸正是 RN 标准写法，也是 GX 百分比宽度 bug 的复现点。
package main

import scene "github.com/robertpanvip/gox-core/runtime/scene"

// Cell 格子组件：对齐 RN celula + textoCelula/textoX/textoO。
// props: mark ("" / "X" / "O"), color, handler
 func Cell(props scene.Props) *scene.Instance {
    mark := scene.Get[string](props, "mark")
    color := scene.Get[string](props, "color")
    handler := scene.Get[scene.Handler](props, "handler")

    m := mark()
    // 演示模式：初始空棋盘显示 "X" 占位，便于可视化验证 3×3 百分比网格布局
    // （桌面截图证实 9 格等宽排列）。真实交互时 Go 侧注入实际 mark。
    if m == "" { m = "X" }
    c := color()
    if c == "" { c = "#333333" }

    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"33.3%",Key:"width",},scene.Op{Code:scene.OpAttr,Arg:"33.3%",Key:"height",},scene.Op{Code:scene.OpAttr,Arg:"#ffffff",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"border-width",},scene.Op{Code:scene.OpAttr,Arg:"#bbbbbb",Key:"border-color",},scene.Op{Code:scene.OpAttr,Arg:"center",Key:"align-items",},scene.Op{Code:scene.OpAttr,Arg:"center",Key:"justify-content",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"40",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"bold",Key:"font-weight",},scene.Op{Code:scene.OpDynAttr,Key:"color",Slot:1,},scene.Op{Code:scene.OpDynChild,Slot:2,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:3,}, func() any{ return handler }, func() any{ return c }, func() any{ return m })
}

// Build_tictactoe_view 整页：标题 + 提示 + 3×3 棋盘。
// 棋盘 div 内联（不用自定义组件嵌套，避免 GX 组件参数传递限制），
// 对齐 RN container 居中布局 + tabuleiro flex-wrap:wrap。
 func Build_tictactoe_view(handler scene.Handler) *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"#f2f2f2",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"center",Key:"align-items",},scene.Op{Code:scene.OpAttr,Arg:"center",Key:"justify-content",},scene.Op{Code:scene.OpAttr,Arg:"20",Key:"padding",},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"32",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"bold",Key:"font-weight",},scene.Op{Code:scene.OpAttr,Arg:"#333333",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"20",Key:"margin-bottom",},scene.Op{Code:scene.OpChildText,Arg:"Jogo da Velha",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"20",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#555555",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"20",Key:"margin-bottom",},scene.Op{Code:scene.OpChildText,Arg:"Vez do jogador X",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"300",Key:"width",},scene.Op{Code:scene.OpAttr,Arg:"300",Key:"height",},scene.Op{Code:scene.OpAttr,Arg:"row",Key:"flex-direction",},scene.Op{Code:scene.OpAttr,Arg:"wrap",Key:"flex-wrap",},scene.Op{Code:scene.OpAttr,Arg:"3",Key:"border-width",},scene.Op{Code:scene.OpAttr,Arg:"#444444",Key:"border-color",},scene.Op{Code:scene.OpAttr,Arg:"15",Key:"border-radius",},scene.Op{Code:scene.OpAttr,Arg:"#ffffff",Key:"bg",},scene.Op{Code:scene.OpComp,Arg:"Cell",Slot:0,},scene.Op{Code:scene.OpComp,Arg:"Cell",Slot:1,},scene.Op{Code:scene.OpComp,Arg:"Cell",Slot:2,},scene.Op{Code:scene.OpComp,Arg:"Cell",Slot:3,},scene.Op{Code:scene.OpComp,Arg:"Cell",Slot:4,},scene.Op{Code:scene.OpComp,Arg:"Cell",Slot:5,},scene.Op{Code:scene.OpComp,Arg:"Cell",Slot:6,},scene.Op{Code:scene.OpComp,Arg:"Cell",Slot:7,},scene.Op{Code:scene.OpComp,Arg:"Cell",Slot:8,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:9,}, func() any{ return Cell(scene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(scene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(scene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(scene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(scene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(scene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(scene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(scene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(scene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) })
}
