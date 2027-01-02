package codegen

import (
	"github.com/llir/llvm/ir"
	"github.com/llir/llvm/ir/constant"
	"github.com/llir/llvm/ir/enum"
	"github.com/llir/llvm/ir/types"
	"github.com/llir/llvm/ir/value"

	"github.com/wf001/modo/pkg/error"
	mTypes "github.com/wf001/modo/pkg/types"
)

// arithmetic
func PreludeAdd(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewAdd(node.IRValue, node.Next.IRValue)
}

func PreludeFAdd(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewFAdd(node.IRValue, node.Next.IRValue)
}

func PreludeSub(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewSub(node.IRValue, node.Next.IRValue)
}
func PreludeFSub(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewFSub(node.IRValue, node.Next.IRValue)
}

func PreludeMul(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewMul(node.IRValue, node.Next.IRValue)
}

func PreludeFMul(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewFMul(node.IRValue, node.Next.IRValue)
}

// The result of sdiv and srem is undefined in LLVM when the divisor is zero.
// It is a function, not inline blocks, because genCondition expects its condition to stay in one block.
func defineCheckDivisor(module *ir.Module, internal *mTypes.Internal) {
	message := module.NewGlobalDef(
		"_constant.string.divide.by.zero",
		constant.NewCharArrayFromString(error.ERROR_RUNTINME+": divide by zero\x00"),
	)
	message.Immutable = true

	divisor := ir.NewParam("divisor", types.I32)
	fn := module.NewFunc("_check.divisor", types.Void, divisor)
	entry := fn.NewBlock("entry")
	zero := fn.NewBlock("zero")
	nonZero := fn.NewBlock("non.zero")

	entry.NewCondBr(entry.NewICmp(enum.IPredEQ, divisor, mTypes.I32zero), zero, nonZero)
	messagePtr := zero.NewGetElementPtr(message.ContentType, message, mTypes.I32zero, mTypes.I32zero)
	zero.NewCall(internal.Cstd.Errx, mTypes.I32one, messagePtr)
	zero.NewUnreachable()
	nonZero.NewRet(nil)

	internal.CheckDivisor = fn
}

func PreludeDiv(ctx *Context, node *mTypes.Node) value.Value {
	ctx.block.NewCall(ctx.internal.CheckDivisor, node.Next.IRValue)
	return ctx.block.NewSDiv(node.IRValue, node.Next.IRValue)
}

func PreludeFDiv(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewFDiv(node.IRValue, node.Next.IRValue)
}

func PreludeMod(ctx *Context, node *mTypes.Node) value.Value {
	ctx.block.NewCall(ctx.internal.CheckDivisor, node.Next.IRValue)
	return ctx.block.NewSRem(node.IRValue, node.Next.IRValue)
}
func PreludeFMod(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewFRem(node.IRValue, node.Next.IRValue)
}

// equality
func PreludeEq(ctx *Context, node *mTypes.Node) value.Value {
	// In case of comparing InstCall, compare the value itself by strcmp, not the address.
	_, ok := node.IRValue.(*ir.InstCall)
	if ok && node.Type != nil && node.Type.Value == mTypes.TY_STR {
		fst := node.IRValue

		node = node.Next
		snd := node.IRValue

		cmpRes := ctx.block.NewCall(ctx.internal.Cstd.Strcmp, fst, snd)
		isEq := ctx.block.NewICmp(enum.IPredEQ, cmpRes, mTypes.I1zero)
		return ctx.block.NewAnd(isEq, mTypes.I1one)

	} else {
		return ctx.block.NewICmp(enum.IPredEQ, node.IRValue, node.Next.IRValue)
	}
}

func PreludeFEq(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewFCmp(enum.FPredOEQ, node.IRValue, node.Next.IRValue)
}

func PreludeGt(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewICmp(enum.IPredSGT, node.IRValue, node.Next.IRValue)
}

func PreludeFGt(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewFCmp(enum.FPredOGT, node.IRValue, node.Next.IRValue)
}

func PreludeLt(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewICmp(enum.IPredSLT, node.IRValue, node.Next.IRValue)
}

func PreludeFLt(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewFCmp(enum.FPredOLT, node.IRValue, node.Next.IRValue)
}

// logical
func PreludeAnd(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewAnd(node.IRValue, node.Next.IRValue)
}
func PreludeOr(ctx *Context, node *mTypes.Node) value.Value {
	return ctx.block.NewOr(node.IRValue, node.Next.IRValue)
}
