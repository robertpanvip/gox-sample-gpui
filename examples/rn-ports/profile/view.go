// RN Profile 卡片界面 —— 对齐 RN 常见的圆形头像写法：
//   <Image style={{width:80, height:80, borderRadius:40}} />  或 CSS border-radius:"50%"
// 圆形头像是 border-radius 百分比的高频场景：Web 浏览器原生支持 "50%"，
// Skia 的 propNum / Rust 的 parse_px 不认 %（修复前退化成直角方块）。
package main

import scene "github.com/robertpanvip/gox-core/runtime/scene"

// Avatar 圆形头像：正方形盒子 + border-radius:50%（RN borderRadius 用数值时等价 width/2）。
 func Avatar(props scene.Props) *scene.Instance {
    url := scene.Get[string](props, "url")
    u := url()
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"96",Key:"width",},scene.Op{Code:scene.OpAttr,Arg:"96",Key:"height",},scene.Op{Code:scene.OpAttr,Arg:"50%",Key:"border-radius",},scene.Op{Code:scene.OpAttr,Arg:"#4a90d9",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"3",Key:"border-width",},scene.Op{Code:scene.OpAttr,Arg:"#ffffff",Key:"border-color",},scene.Op{Code:scene.OpElem,Arg:"img",},scene.Op{Code:scene.OpDynAttr,Key:"src",Slot:0,},scene.Op{Code:scene.OpAttr,Arg:"96",Key:"width",},scene.Op{Code:scene.OpAttr,Arg:"96",Key:"height",},scene.Op{Code:scene.OpAttr,Arg:"50%",Key:"border-radius",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:1,}, func() any{ return u })
}

// Build_profile_view 个人资料卡片：圆形头像 + 用户名 + 副标题。
 func Build_profile_view(handler scene.Handler) *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"1",Key:"flex",},scene.Op{Code:scene.OpAttr,Arg:"#f2f4f7",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"center",Key:"align-items",},scene.Op{Code:scene.OpAttr,Arg:"center",Key:"justify-content",},scene.Op{Code:scene.OpAttr,Arg:"24",Key:"padding",},scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpAttr,Arg:"280",Key:"width",},scene.Op{Code:scene.OpAttr,Arg:"220",Key:"height",},scene.Op{Code:scene.OpAttr,Arg:"#ffffff",Key:"bg",},scene.Op{Code:scene.OpAttr,Arg:"16",Key:"border-radius",},scene.Op{Code:scene.OpAttr,Arg:"center",Key:"align-items",},scene.Op{Code:scene.OpAttr,Arg:"24",Key:"padding",},scene.Op{Code:scene.OpComp,Arg:"Avatar",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"22",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"bold",Key:"font-weight",},scene.Op{Code:scene.OpAttr,Arg:"#222222",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"16",Key:"margin-top",},scene.Op{Code:scene.OpChildText,Arg:"Alex Chen",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpAttr,Arg:"14",Key:"font-size",},scene.Op{Code:scene.OpAttr,Arg:"#888888",Key:"color",},scene.Op{Code:scene.OpAttr,Arg:"6",Key:"margin-top",},scene.Op{Code:scene.OpChildText,Arg:"React Native Developer",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:1,}, func() any{ return Avatar(scene.Props{"url":"","handler":func() any{ return handler },}) })
}
