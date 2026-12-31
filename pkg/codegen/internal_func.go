package codegen

import (
	"github.com/llir/llvm/ir"
	"github.com/llir/llvm/ir/constant"
	"github.com/llir/llvm/ir/enum"
	"github.com/llir/llvm/ir/types"
	"github.com/llir/llvm/ir/value"

	mTypes "github.com/wf001/modo/pkg/types"
)

const stderrFd = 2

// Defines a function that stops the program when the divisor is zero, because the result of
// sdiv and srem is undefined in LLVM in that case.
func defineCheckedDivision(
	module *ir.Module,
	internal *mTypes.Internal,
	name string,
	operate func(*ir.Block, value.Value, value.Value) value.Value,
) *ir.Func {
	dividend := ir.NewParam("dividend", types.I32)
	divisor := ir.NewParam("divisor", types.I32)
	fn := module.NewFunc(name, types.I32, dividend, divisor)
	fn.Linkage = enum.LinkageInternal

	entry := fn.NewBlock("entry")
	divide := fn.NewBlock("divide")
	divideByZero := fn.NewBlock("divide.by.zero")

	isZero := entry.NewICmp(enum.IPredEQ, divisor, mTypes.I32zero)
	entry.NewCondBr(isZero, divideByZero, divide)

	divide.NewRet(operate(divide, dividend, divisor))

	message := internal.GlobalConst.StringDivideByZero
	messagePtr := divideByZero.NewGetElementPtr(
		message.ContentType,
		message,
		mTypes.I32zero,
		mTypes.I32zero,
	)
	length := message.ContentType.(*types.ArrayType).Len
	divideByZero.NewCall(
		internal.Cstd.Write,
		constant.NewInt(types.I32, stderrFd),
		messagePtr,
		constant.NewInt(types.I64, int64(length)),
	)
	divideByZero.NewCall(internal.Cstd.Exit, mTypes.I32one)
	divideByZero.NewUnreachable()

	return fn
}

func defineInternalFunc(module *ir.Module, internal *mTypes.Internal) {
	internal.Func = &mTypes.InternalFunc{
		Div: defineCheckedDivision(module, internal, "_modo.div",
			func(b *ir.Block, x, y value.Value) value.Value { return b.NewSDiv(x, y) }),
		Mod: defineCheckedDivision(module, internal, "_modo.mod",
			func(b *ir.Block, x, y value.Value) value.Value { return b.NewSRem(x, y) }),
	}
}
