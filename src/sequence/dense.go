package sequence

// These messages are observable Result payloads in execution and proofs.
const (
	InvalidDimension = "invalid tensor dimension"
	InvalidReshape   = "tensor shape mismatch or overflow"
	InvalidBroadcast = "tensor broadcast shape mismatch, overflow or allocation limit"
	UnequalShapes    = "elementwise arithmetic requires equal shapes; use broadcastTo explicitly"
	ElementwiseLimit = "elementwise output size limit"
	InvalidMatmul    = "matmul requires matching batch shapes and inner dimensions"
	MatmulLimit      = "matmul output size or overflow"
	EmptyAxis        = "empty reduction axis"
)
