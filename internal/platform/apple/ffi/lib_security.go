//go:build darwin

package ffi

import (
	"github.com/ebitengine/purego/objc"
)

// Security's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type securityCalls interface {
	//c0:fn symSecCertificateCopyData
	SecCertificateCopyData(certificate uintptr) uintptr
	//c0:fn symSecCertificateCreateWithData
	SecCertificateCreateWithData(a0 uintptr, a1 objc.ID) uintptr
	//c0:fn symSecCopyErrorMessageString
	SecCopyErrorMessageString(status int32, reserved uintptr) uintptr
	//c0:fn symSecItemAdd
	SecItemAdd(attributes objc.ID, result *uintptr) int32
	//c0:fn symSecItemCopyMatching
	SecItemCopyMatching(query objc.ID, result *uintptr) int32
	//c0:fn symSecItemDelete
	SecItemDelete(query objc.ID) int32
	//c0:fn symSecItemUpdate
	SecItemUpdate(query objc.ID, change objc.ID) int32
	//c0:fn symSecPolicyCreateSSL
	SecPolicyCreateSSL(a0 bool, a1 objc.ID) uintptr
	//c0:fn symSecTrustCreateWithCertificates
	SecTrustCreateWithCertificates(a0 uintptr, a1 uintptr, a2 *uintptr) int32
	//c0:fn symSecTrustEvaluateWithError
	SecTrustEvaluateWithError(a0 uintptr, a1 uintptr) bool
	//c0:fn symSecTrustGetCertificateAtIndex
	SecTrustGetCertificateAtIndex(trust uintptr, index int) uintptr
	//c0:fn symSecTrustSetAnchorCertificates
	SecTrustSetAnchorCertificates(a0 uintptr, a1 objc.ID) int32
	//c0:fn symSecTrustSetAnchorCertificatesOnly
	SecTrustSetAnchorCertificatesOnly(a0 uintptr, a1 bool) int32
	//c0:fn symSecTrustSetNetworkFetchAllowed
	SecTrustSetNetworkFetchAllowed(a0 uintptr, a1 bool) int32
	//c0:fn symSecTrustSetVerifyDate
	SecTrustSetVerifyDate(a0 uintptr, a1 objc.ID) int32
}

var (
	symSecCertificateCopyData            uintptr
	symSecCertificateCreateWithData      uintptr
	symSecCopyErrorMessageString         uintptr
	symSecItemAdd                        uintptr
	symSecItemCopyMatching               uintptr
	symSecItemDelete                     uintptr
	symSecItemUpdate                     uintptr
	symSecPolicyCreateSSL                uintptr
	symSecTrustCreateWithCertificates    uintptr
	symSecTrustEvaluateWithError         uintptr
	symSecTrustGetCertificateAtIndex     uintptr
	symSecTrustSetAnchorCertificates     uintptr
	symSecTrustSetAnchorCertificatesOnly uintptr
	symSecTrustSetNetworkFetchAllowed    uintptr
	symSecTrustSetVerifyDate             uintptr
)

func init() {
	securityLib.bind(&symSecCertificateCopyData, "SecCertificateCopyData")
	securityLib.bind(&symSecCertificateCreateWithData, "SecCertificateCreateWithData")
	securityLib.bind(&symSecCopyErrorMessageString, "SecCopyErrorMessageString")
	securityLib.bind(&symSecItemAdd, "SecItemAdd")
	securityLib.bind(&symSecItemCopyMatching, "SecItemCopyMatching")
	securityLib.bind(&symSecItemDelete, "SecItemDelete")
	securityLib.bind(&symSecItemUpdate, "SecItemUpdate")
	securityLib.bind(&symSecPolicyCreateSSL, "SecPolicyCreateSSL")
	securityLib.bind(&symSecTrustCreateWithCertificates, "SecTrustCreateWithCertificates")
	securityLib.bind(&symSecTrustEvaluateWithError, "SecTrustEvaluateWithError")
	securityLib.bind(&symSecTrustGetCertificateAtIndex, "SecTrustGetCertificateAtIndex")
	securityLib.bind(&symSecTrustSetAnchorCertificates, "SecTrustSetAnchorCertificates")
	securityLib.bind(&symSecTrustSetAnchorCertificatesOnly, "SecTrustSetAnchorCertificatesOnly")
	securityLib.bind(&symSecTrustSetNetworkFetchAllowed, "SecTrustSetNetworkFetchAllowed")
	securityLib.bind(&symSecTrustSetVerifyDate, "SecTrustSetVerifyDate")
}
