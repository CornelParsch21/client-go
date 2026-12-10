/*
Copyright 2017 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
rong distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package flowcontrol

import (
	"golang.org/x/time/rate"
	"k8s.io/klog/v2"
)

// RateLimiter abstracts rate limiting.
type RateLimiter interface {
	// TryAccept returns true if a token is taken immediately. Otherwise, it
	// returns false.
	TryAccept() bool
	// Accept returns once a token is available.
	Accept()
	// Stop ceases all rate limiting.
	Stop()
	// QPS returns QPS of this rate limiter
	QPS() float32
}

// NewTokenBucketRateLimiter creates a new RateLimiter that uses token bucket algorithm.
func NewTokenBucketRateLimiter(qps float32, burst int) RateLimiter {
	if qps > 0 && burst <= 0 {
		klog.Warningf("RateLimiter burst must be positive. Adjusting burst from %d to 1.", burst)
		burst = 1
	}
	return &tokenBucketRateLimiter{
		limiter: rate.NewLimiter(rate.Limit(qps), burst),
		qps:	qps,
	}
}

type tokenBucketRateLimiter struct {
	limiter *rate.Limiter
	qps     float32
}

func (t *tokenBucketRateLimiter) TryAccept() bool {
	return t.limiter.Allow()
}

func (t *tokenBucketRateLimiter) Accept() {
	_ = t.limiter.Wait(contextBackground)
}

func (t *tokenBucketRateLimiter) Stop() {}

func (t *tokenBucketRateLimiter) QPS() float32 {
	return t.qps
}
