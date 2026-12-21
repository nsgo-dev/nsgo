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
	SecCertificateCreateWithData(allocator uintptr, data objc.ID) uintptr
	//c0:fn symSecCopyErrorMessageString
	SecCopyErrorMessageString(status int32, reserved uintptr) uintptr
	//c0:fn symSecItemAdd
	SecItemAdd(attributes objc.ID, result *uintptr) int32
	//c0:fn symSecItemCopyMatching
	SecItemCopyMatching(query objc.ID, result *uintptr) int32
	//c0:fn symSecItemDelete
	SecItemDelete(query objc.ID) int32
	//c0:fn symSecItemUpdate
	SecItemUpdate(query objc.ID, attributesToUpdate objc.ID) int32
	//c0:fn symSecPolicyCreateSSL
	SecPolicyCreateSSL(server bool, hostname objc.ID) uintptr
	//c0:fn symSecTrustCreateWithCertificates
	SecTrustCreateWithCertificates(certificates uintptr, policies uintptr, trust *uintptr) int32
	//c0:fn symSecTrustEvaluateWithError
	SecTrustEvaluateWithError(trust uintptr, errorArg uintptr) bool
	//c0:fn symSecTrustGetCertificateAtIndex
	SecTrustGetCertificateAtIndex(trust uintptr, ix int) uintptr
	//c0:fn symSecTrustSetAnchorCertificates
	SecTrustSetAnchorCertificates(trust uintptr, anchorCertificates objc.ID) int32
	//c0:fn symSecTrustSetAnchorCertificatesOnly
	SecTrustSetAnchorCertificatesOnly(trust uintptr, anchorCertificatesOnly bool) int32
	//c0:fn symSecTrustSetNetworkFetchAllowed
	SecTrustSetNetworkFetchAllowed(trust uintptr, allowFetch bool) int32
	//c0:fn symSecTrustSetVerifyDate
	SecTrustSetVerifyDate(trust uintptr, verifyDate objc.ID) int32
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
