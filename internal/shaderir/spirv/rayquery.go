package spirv

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

func (fe *funcEmitter) emitRayQueryPtr(arg *shaderir.Expr) (uint32, error) {
	ptr, err := fe.emitPtr(arg)
	if err != nil {
		return 0, fmt.Errorf("ray query argument: %w", err)
	}
	if ptr.irType.Main != shaderir.RayQuery {
		return 0, fmt.Errorf("ray query argument has type %s, want ray_query", ptr.irType)
	}
	return ptr.ptrID, nil
}

// emitRayQueryInitialize lowers WGSL rayQueryInitialize(&q, accel, desc) into
// SPV_KHR_ray_query's OpRayQueryInitializeKHR.
//
// RayDesc fields (shaderir.RayDescType):
//
//	0: flags (u32), 1: cull_mask (u32), 2: t_min (f32), 3: t_max (f32),
//	4: origin (vec3<f32>), 5: dir (vec3<f32>).
//
// OpRayQueryInitializeKHR operand order:
//
//	RayQuery, Accel, RayFlags, CullMask, RayOrigin, RayTMin, RayDirection, RayTMax.
func (fe *funcEmitter) emitRayQueryInitialize(qArg, asArg, descArg *shaderir.Expr) error {
	fe.b.usesRayQuery = true
	fe.b.addCapability(capRayQueryKHR)
	fe.b.addExtension("SPV_KHR_ray_query")

	qPtr, err := fe.emitRayQueryPtr(qArg)
	if err != nil {
		return err
	}
	asID, asT, err := fe.emitExpr(asArg, shaderir.Type{Main: shaderir.AccelerationStructure})
	if err != nil {
		return err
	}
	if asT.Main != shaderir.AccelerationStructure {
		return fmt.Errorf("rayQueryInitialize acceleration structure has type %s", asT)
	}
	descID, _, err := fe.emitExpr(descArg, shaderir.RayDescType())
	if err != nil {
		return err
	}

	u32T := fe.b.uintType()
	f32T := fe.b.floatType()
	vec3T := fe.b.vecType(f32T, 3)

	flags := fe.b.allocID()
	fe.emit(opCompositeExtract, u32T, flags, descID, 0)
	cullMask := fe.b.allocID()
	fe.emit(opCompositeExtract, u32T, cullMask, descID, 1)
	tMin := fe.b.allocID()
	fe.emit(opCompositeExtract, f32T, tMin, descID, 2)
	tMax := fe.b.allocID()
	fe.emit(opCompositeExtract, f32T, tMax, descID, 3)
	origin := fe.b.allocID()
	fe.emit(opCompositeExtract, vec3T, origin, descID, 4)
	dir := fe.b.allocID()
	fe.emit(opCompositeExtract, vec3T, dir, descID, 5)

	fe.emit(opRayQueryInitializeKHR, qPtr, asID, flags, cullMask, origin, tMin, dir, tMax)
	return nil
}

func (fe *funcEmitter) emitRayQueryProceed(qArg *shaderir.Expr) (uint32, error) {
	fe.b.usesRayQuery = true
	fe.b.addCapability(capRayQueryKHR)
	fe.b.addExtension("SPV_KHR_ray_query")

	qPtr, err := fe.emitRayQueryPtr(qArg)
	if err != nil {
		return 0, err
	}
	res := fe.b.allocID()
	fe.emit(opRayQueryProceedKHR, fe.b.boolType(), res, qPtr)
	return res, nil
}

func (fe *funcEmitter) emitRayQueryConfirmIntersection(qArg *shaderir.Expr) error {
	fe.b.usesRayQuery = true
	fe.b.addCapability(capRayQueryKHR)
	fe.b.addExtension("SPV_KHR_ray_query")

	qPtr, err := fe.emitRayQueryPtr(qArg)
	if err != nil {
		return err
	}
	fe.emit(opRayQueryConfirmIntersectionKHR, qPtr)
	return nil
}

func (fe *funcEmitter) emitRayQueryTerminate(qArg *shaderir.Expr) error {
	fe.b.usesRayQuery = true
	fe.b.addCapability(capRayQueryKHR)
	fe.b.addExtension("SPV_KHR_ray_query")

	qPtr, err := fe.emitRayQueryPtr(qArg)
	if err != nil {
		return err
	}
	fe.emit(opRayQueryTerminateKHR, qPtr)
	return nil
}

// emitRayQueryGetIntersection calls a shared SPIR-V helper that reads either
// the committed or candidate intersection of q into a RayIntersection struct.
func (fe *funcEmitter) emitRayQueryGetIntersection(qArg *shaderir.Expr, committed bool) (uint32, error) {
	fe.b.usesRayQuery = true
	fe.b.addCapability(capRayQueryKHR)
	fe.b.addExtension("SPV_KHR_ray_query")

	qPtr, err := fe.emitRayQueryPtr(qArg)
	if err != nil {
		return 0, err
	}
	helperID, err := fe.b.ensureRayQueryIntersectionHelper(committed)
	if err != nil {
		return 0, err
	}
	hitSpv, err := fe.b.logicalType(shaderir.RayIntersectionType())
	if err != nil {
		return 0, err
	}
	res := fe.b.allocID()
	fe.emit(opFunctionCall, hitSpv, res, helperID, qPtr)
	return res, nil
}

func (b *builder) ensureRayQueryIntersectionHelper(committed bool) (uint32, error) {
	if committed && b.rqCommittedFnID != 0 {
		return b.rqCommittedFnID, nil
	}
	if !committed && b.rqCandidateFnID != 0 {
		return b.rqCandidateFnID, nil
	}

	hitIR := shaderir.RayIntersectionType()
	hitSpv, err := b.logicalType(hitIR)
	if err != nil {
		return 0, err
	}
	rqType := b.rayQueryType()
	rqPtrType := b.ptrType(storageClassFunction, rqType)
	fnTypeID := b.funcType(hitSpv, rqPtrType)

	fnID := b.allocID()
	if committed {
		b.rqCommittedFnID = fnID
		b.addName(fnID, "nsgo_rq_committed")
	} else {
		b.rqCandidateFnID = fnID
		b.addName(fnID, "nsgo_rq_candidate")
	}

	fe := &funcEmitter{
		b:          b,
		fnID:       fnID,
		retIRType:  hitIR,
		retSpvType: hitSpv,
		entryLabel: b.allocID(),
	}
	fe.curBlockID = fe.entryLabel

	qParam := b.allocID()
	emitOp(&fe.paramInstrs, opFunctionParameter, rqPtrType, qParam)

	resVar := fe.allocLocalVar(hitSpv)
	fe.emit(opStore, resVar, b.constNull(hitSpv))

	u32T := b.uintType()
	f32T := b.floatType()
	boolT := b.boolType()
	vec2T := b.vecType(f32T, 2)
	mat4x3T := b.matType(4, 3)

	var interConst uint32
	var triSpvKind uint32
	if committed {
		interConst = b.constU32(rayQueryIntersectionCommitted)
		triSpvKind = b.constU32(rayQueryCommittedTriangle)
	} else {
		interConst = b.constU32(rayQueryIntersectionCandidate)
		triSpvKind = b.constU32(rayQueryCandidateTriangle)
	}

	// Only query triangle intersection attributes when an intersection is a
	// triangle; querying attributes on RayQueryCommittedIntersectionNoneKHR is
	// undefined in Vulkan.
	spvKind := b.allocID()
	fe.emit(opRayQueryGetIntersectionTypeKHR, u32T, spvKind, qParam, interConst)
	isTri := b.allocID()
	fe.emit(opIEqual, boolT, isTri, spvKind, triSpvKind)

	hitLabel := b.allocID()
	mergeLabel := b.allocID()
	fe.emit(opSelectionMerge, mergeLabel, selectionControlNone)
	fe.emit(opBranchConditional, isTri, hitLabel, mergeLabel)

	fe.startBlock(hitLabel)
	tVal := b.allocID()
	fe.emit(opRayQueryGetIntersectionTKHR, f32T, tVal, qParam, interConst)
	customIdx := b.allocID()
	fe.emit(opRayQueryGetIntersectionInstanceCustomIndexKHR, u32T, customIdx, qParam, interConst)
	instIdx := b.allocID()
	fe.emit(opRayQueryGetIntersectionInstanceIdKHR, u32T, instIdx, qParam, interConst)
	sbtOff := b.allocID()
	fe.emit(opRayQueryGetIntersectionInstanceSBTRecordOffsetKHR, u32T, sbtOff, qParam, interConst)
	geomIdx := b.allocID()
	fe.emit(opRayQueryGetIntersectionGeometryIndexKHR, u32T, geomIdx, qParam, interConst)
	primIdx := b.allocID()
	fe.emit(opRayQueryGetIntersectionPrimitiveIndexKHR, u32T, primIdx, qParam, interConst)
	bary := b.allocID()
	fe.emit(opRayQueryGetIntersectionBarycentricsKHR, vec2T, bary, qParam, interConst)
	frontFace := b.allocID()
	fe.emit(opRayQueryGetIntersectionFrontFaceKHR, boolT, frontFace, qParam, interConst)
	o2w := b.allocID()
	fe.emit(opRayQueryGetIntersectionObjectToWorldKHR, mat4x3T, o2w, qParam, interConst)
	w2o := b.allocID()
	fe.emit(opRayQueryGetIntersectionWorldToObjectKHR, mat4x3T, w2o, qParam, interConst)

	// RayIntersection field order matches shaderir.RayIntersectionType:
	// kind, t, instance_custom_data, instance_index, sbt_record_offset,
	// geometry_index, primitive_index, barycentrics, front_face,
	// object_to_world, world_to_object.
	hitVal := b.allocID()
	fe.emit(opCompositeConstruct, hitSpv, hitVal,
		b.constU32(wgslRayIntersectionTriangle),
		tVal,
		customIdx,
		instIdx,
		sbtOff,
		geomIdx,
		primIdx,
		bary,
		frontFace,
		o2w,
		w2o,
	)
	fe.emit(opStore, resVar, hitVal)
	fe.emit(opBranch, mergeLabel)

	fe.startBlock(mergeLabel)
	retVal := b.allocID()
	fe.emit(opLoad, hitSpv, retVal, resVar)
	fe.emit(opReturnValue, retVal)

	// Emit the helper function immediately into b.functions (which is valid
	// because SPIR-V allows functions in any order, and we are outside any
	// currently-appended function since writeTo runs after emitBlock finishes).
	fe.writeTo(&b.functions, fnTypeID)
	return fnID, nil
}
