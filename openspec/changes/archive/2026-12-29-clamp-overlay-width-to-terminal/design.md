决策: 将 overlayInnerW 的下限从 minW 改为可用宽度本身（至少 1），上限仍为 idealW；minW 参数保留但仅在可用宽度允许时作为下限? 简化: avail := W-10; if avail < minW { avail = avail } → 直接不抬到 minW；下限 1。

备选方案: 在渲染层做 clip：边框仍会超宽。

取舍: 最小宽度约束让位于“不超出终端”这一硬约束。
