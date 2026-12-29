## 决策

新增 `overlayBodyAvailFor(hintRows int)`：`bodyAvail = H - (boxBorderH + boxPadV + outerMargin + titleRows(2) + hintRows)`，下限 1；`overlayBodyAvail()` 保留为其对 hintRows=2 的调用以兼容队列与光标可见性逻辑。帮助与信息浮层翻页动作使用 `overlayBodyAvailFor(3)`。

## 备选方案

- 合并帮助/信息 footer 的空行与关闭提示行来统一为两行：会改变渲染布局与 golden 快照，且关闭提示行有可读性价值。

## 取舍

只修滚动页大小，渲染输出保持不变。
