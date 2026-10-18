/*
 *    Copyright 2026 404Setup
 *
 *    Licensed under the Apache License, Version 2.0 (the "License");
 *    you may not use this file except in compliance with the License.
 *    You may obtain a copy of the License at
 *
 *        http://www.apache.org/licenses/LICENSE-2.0
 *
 *    Unless required by applicable law or agreed to in writing, software
 *    distributed under the License is distributed on an "AS IS" BASIS,
 *    WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *    See the License for the specific language governing permissions and
 *    limitations under the License.
 */

package pb

// Regenerate from the repository root (preferred):
//
//	protoc -I proto --go_out=. --go_opt=module=github.com/404Setup/RenoP \
//	  proto/api/v1/api.proto \
//	  proto/api/v1/common.proto \
//	  proto/api/v1/account.proto \
//	  proto/api/v1/auth.proto \
//	  proto/api/v1/api_token.proto \
//	  proto/api/v1/mail.proto \
//	  proto/api/v1/message.proto \
//	  proto/api/v1/repository.proto \
//	  proto/api/v1/gpg.proto \
//	  proto/api/v1/audit.proto \
//	  proto/api/v1/traffic.proto \
//	  proto/api/v1/updater.proto \
//	  proto/api/v1/system.proto \
//	  proto/api/v1/oauth_server.proto \
//	  proto/storage/v1/session.proto
//
// Or via go generate from this package directory:
//
//go:generate protoc -I ../../proto --go_out=../.. --go_opt=module=github.com/404Setup/RenoP ../../proto/api/v1/api.proto ../../proto/storage/v1/session.proto
