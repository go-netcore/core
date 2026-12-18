// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package logging provide logger components.
//
// The package implements a GO-NETCORE style simple logger.
//
// IsEnabled, Log, LogPrefixedf, and LogRecord panic when given an unknown level.
//
// # Output format:
//
// yyyy-MM-dd hh:mm:ss [{log_level}] -> {your_log_text}
//
// Example:
//
//	logger := &CoreLogger{}
//	// must be initialized
//	logger.Ctor()
//
//	// format: 2022-04-01 09:37:06 [INFO] -> this is the log for test 0
//	logger.Log(INFORMATION, "%s %s %d", "this", " is the log for test", 0)
//
//	// format: 2022-04-01 09:37:06 [INFO] -> this is the log for test 0
//	logger.Information("%s %s %d", "this", "is the log for test", 1)
//
//	// format: 2022-04-01 09:37:06 [WARNING] -> this is the log for test 0
//	logger.Warning("%s %s %d", "this", "is the log for test", 2)
//
//	// format: 2022-04-01 09:37:06 [DEBUG] -> this is the log for test 0
//	logger.Debug("%s %s %d", "this", "is the log for test", 3)
//
//	// format: 2022-04-01 09:37:06 [ERROR] -> this is the log for test 0
//	logger.Error("%s %s %d", "this", "is the log for test", 3)
//
//	// format: 2022-04-01 09:37:06 [ERROR] -> some_path/SomeObject - this is the log for test 0
//	logger.LogCore(core.TypeOf[SomeObject], INFORMATION, "%s %s %d", "this", "is the log for test", 6)
//
//	// format: 2022-04-01 09:37:06 [INFO] -> service/cache - hit=1
//	logger.LogPrefixedf(INFORMATION, "service/cache", "hit=%d", 1)
//
//	// format: 2022-04-01 09:37:06 [INFO] -> service/cache - raw=100%
//	logger.LogRecord(INFORMATION, "service/cache", []byte("raw=100%"))
//
// # Core Object
//
// ILogger,
// Logger,
// Options
package logging

// @ Create by 18lii 2022-4-??
