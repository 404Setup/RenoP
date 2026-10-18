/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

declare const __RENOP_SIGNING_CERT_FINGERPRINTS__: string | undefined;

const APK_SIG_MAGIC = 'APK Sig Block 42';
const BLOCK_ID_SCHEME_V2 = 0x7109871a;
const MAX_SIGNING_BLOCK_SIZE = 1 << 20;
const CONTENT_CHUNK_SIZE = 1 << 20;
const FOOTER_SIZE = 24;

export const ALG_RSA_PSS_SHA256 = 0x0103;
export const ALG_RSA_PSS_SHA512 = 0x0104;
export const ALG_ECDSA_SHA256 = 0x0201;
export const ALG_ECDSA_SHA512 = 0x0202;
export const ALG_ED25519 = 0x0301;

const fingerprintPattern = /^[0-9a-f]{64}$/;
const textDecoder = new TextDecoder();

export interface UpdateTrustConfig {
    readonly certFingerprints: string;
}

export interface VerifiedExecutableSignature {
    payloadSize: number;
    fingerprint: string;
    notBefore: number;
    notAfter: number;
    algorithms: number[];
}

export const updateTrust: UpdateTrustConfig = Object.freeze({
    certFingerprints: typeof __RENOP_SIGNING_CERT_FINGERPRINTS__ === 'string' ? __RENOP_SIGNING_CERT_FINGERPRINTS__ : '',
});

function bytesEqual(a: Uint8Array, b: Uint8Array): boolean {
    if (a.length !== b.length) return false;
    let diff = 0;
    for (let i = 0; i < a.length; i++) diff |= a[i] ^ b[i];
    return diff === 0;
}

function toHex(bytes: Uint8Array): string {
    return Array.from(bytes, byte => byte.toString(16).padStart(2, '0')).join('');
}

export async function sha256Hex(value: Uint8Array): Promise<string> {
    const digest = new Uint8Array(await crypto.subtle.digest('SHA-256', value as BufferSource));
    return toHex(digest);
}

function readU32LE(view: DataView, offset: number): number {
    return view.getUint32(offset, true);
}

function readU64LE(view: DataView, offset: number): number {
    const low = view.getUint32(offset, true);
    const high = view.getUint32(offset + 4, true);
    const value = high * 0x100000000 + low;
    if (!Number.isSafeInteger(value)) throw new Error('signature_unverified');
    return value;
}

function readLenPrefixed(bytes: Uint8Array, state: { offset: number }): Uint8Array {
    if (state.offset + 4 > bytes.length) throw new Error('signature_unverified');
    const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
    const length = readU32LE(view, state.offset);
    state.offset += 4;
    if (length > bytes.length - state.offset) throw new Error('signature_unverified');
    const slice = bytes.subarray(state.offset, state.offset + length);
    state.offset += length;
    return slice;
}

function isSupportedAlg(alg: number): boolean {
    return alg === ALG_RSA_PSS_SHA256 || alg === ALG_RSA_PSS_SHA512 ||
        alg === ALG_ECDSA_SHA256 || alg === ALG_ECDSA_SHA512 || alg === ALG_ED25519;
}

function hashNameForAlg(alg: number): 'SHA-256' | 'SHA-512' {
    if (alg === ALG_RSA_PSS_SHA512 || alg === ALG_ECDSA_SHA512) return 'SHA-512';
    return 'SHA-256';
}

async function computeChunkedDigest(payload: Uint8Array, alg: number): Promise<Uint8Array> {
    const hashName = hashNameForAlg(alg);
    const digestLen = hashName === 'SHA-512' ? 64 : 32;
    const numChunks = payload.length === 0 ? 0 : Math.ceil(payload.length / CONTENT_CHUNK_SIZE);
    const topInput = new Uint8Array(5 + numChunks * digestLen);
    topInput[0] = 0xa5;
    new DataView(topInput.buffer).setUint32(1, numChunks, true);

    for (let i = 0; i < numChunks; i++) {
        const start = i * CONTENT_CHUNK_SIZE;
        const end = Math.min(payload.length, start + CONTENT_CHUNK_SIZE);
        const chunk = payload.subarray(start, end);
        const chunkInput = new Uint8Array(5 + chunk.length);
        chunkInput[0] = 0x5a;
        new DataView(chunkInput.buffer).setUint32(1, chunk.length, true);
        chunkInput.set(chunk, 5);
        const digest = new Uint8Array(await crypto.subtle.digest(hashName, chunkInput as BufferSource));
        topInput.set(digest, 5 + i * digestLen);
    }

    return new Uint8Array(await crypto.subtle.digest(hashName, topInput as BufferSource));
}

interface Asn1Node {
    tag: number;
    start: number;
    contentStart: number;
    end: number;
}

function readAsn1(bytes: Uint8Array, offset: number, limit: number = bytes.length): Asn1Node {
    if (offset + 2 > limit) throw new Error('signature_unverified');
    const tag = bytes[offset];
    let len = bytes[offset + 1];
    let pos = offset + 2;
    if (len & 0x80) {
        const count = len & 0x7f;
        if (count === 0 || count > 4 || pos + count > limit) throw new Error('signature_unverified');
        len = 0;
        for (let i = 0; i < count; i++) len = (len << 8) | bytes[pos++];
    }
    if (len < 0 || pos + len > limit) throw new Error('signature_unverified');
    return {tag, start: offset, contentStart: pos, end: pos + len};
}

function parseAsn1Time(bytes: Uint8Array, node: Asn1Node): number {
    const text = textDecoder.decode(bytes.subarray(node.contentStart, node.end));
    let match: RegExpMatchArray | null;
    let year: number;
    if (node.tag === 0x17) {
        match = text.match(/^(\d{2})(\d{2})(\d{2})(\d{2})(\d{2})(\d{2})Z$/);
        if (!match) throw new Error('signature_unverified');
        const yy = Number(match[1]);
        year = yy >= 50 ? 1900 + yy : 2000 + yy;
    } else if (node.tag === 0x18) {
        match = text.match(/^(\d{4})(\d{2})(\d{2})(\d{2})(\d{2})(\d{2})Z$/);
        if (!match) throw new Error('signature_unverified');
        year = Number(match[1]);
    } else {
        throw new Error('signature_unverified');
    }
    return Date.UTC(year, Number(match[2]) - 1, Number(match[3]), Number(match[4]), Number(match[5]), Number(match[6]));
}

function parseCertificateInfo(certDER: Uint8Array): { notBefore: number; notAfter: number; spki: Uint8Array } {
    const cert = readAsn1(certDER, 0);
    if (cert.tag !== 0x30 || cert.end !== certDER.length) throw new Error('signature_unverified');
    const tbs = readAsn1(certDER, cert.contentStart, cert.end);
    if (tbs.tag !== 0x30) throw new Error('signature_unverified');

    let pos = tbs.contentStart;
    const first = readAsn1(certDER, pos, tbs.end);
    if (first.tag === 0xa0) pos = first.end; // optional [0] version
    pos = readAsn1(certDER, pos, tbs.end).end; // serialNumber
    pos = readAsn1(certDER, pos, tbs.end).end; // signature
    pos = readAsn1(certDER, pos, tbs.end).end; // issuer
    const validity = readAsn1(certDER, pos, tbs.end);
    if (validity.tag !== 0x30) throw new Error('signature_unverified');
    const notBeforeNode = readAsn1(certDER, validity.contentStart, validity.end);
    const notAfterNode = readAsn1(certDER, notBeforeNode.end, validity.end);
    const notBefore = parseAsn1Time(certDER, notBeforeNode);
    const notAfter = parseAsn1Time(certDER, notAfterNode);
    pos = validity.end;
    pos = readAsn1(certDER, pos, tbs.end).end; // subject
    const spkiNode = readAsn1(certDER, pos, tbs.end);
    if (spkiNode.tag !== 0x30) throw new Error('signature_unverified');
    return {notBefore, notAfter, spki: certDER.subarray(spkiNode.start, spkiNode.end)};
}

function derEcdsaToP1363(der: Uint8Array, fieldSize: number): Uint8Array {
    const seq = readAsn1(der, 0);
    if (seq.tag !== 0x30 || seq.end !== der.length) throw new Error('signature_unverified');
    const rNode = readAsn1(der, seq.contentStart, seq.end);
    const sNode = readAsn1(der, rNode.end, seq.end);
    if (rNode.tag !== 0x02 || sNode.tag !== 0x02 || sNode.end !== seq.end) throw new Error('signature_unverified');
    const out = new Uint8Array(fieldSize * 2);
    const copyInt = (node: Asn1Node, destOffset: number) => {
        let slice = der.subarray(node.contentStart, node.end);
        while (slice.length > 0 && slice[0] === 0) slice = slice.subarray(1);
        if (slice.length > fieldSize) throw new Error('signature_unverified');
        out.set(slice, destOffset + (fieldSize - slice.length));
    };
    copyInt(rNode, 0);
    copyInt(sNode, fieldSize);
    return out;
}

function parseTrustedFingerprints(trust: UpdateTrustConfig): string[] {
    const raw = String(trust.certFingerprints || '').trim();
    if (!raw) return [];
    const fps = raw.split(',').map(part => part.trim().toLowerCase()).filter(Boolean);
    if (fps.some(fp => !fingerprintPattern.test(fp))) throw new Error('signature_unverified');
    return fps;
}

async function verifySignatureBytes(
    spki: Uint8Array,
    alg: number,
    signedData: Uint8Array,
    signature: Uint8Array,
): Promise<boolean> {
    if (alg === ALG_ED25519) {
        const key = await crypto.subtle.importKey('spki', spki as BufferSource, 'Ed25519', false, ['verify']);
        return crypto.subtle.verify('Ed25519', key, signature as BufferSource, signedData as BufferSource);
    }
    if (alg === ALG_ECDSA_SHA256 || alg === ALG_ECDSA_SHA512) {
        const curve = alg === ALG_ECDSA_SHA512 ? 'P-384' : 'P-256';
        const fieldSize = alg === ALG_ECDSA_SHA512 ? 48 : 32;
        const hash = hashNameForAlg(alg);
        const key = await crypto.subtle.importKey('spki', spki as BufferSource, {name: 'ECDSA', namedCurve: curve}, false, ['verify']);
        const rawSig = derEcdsaToP1363(signature, fieldSize);
        return crypto.subtle.verify({name: 'ECDSA', hash}, key, rawSig as BufferSource, signedData as BufferSource);
    }
    if (alg === ALG_RSA_PSS_SHA256 || alg === ALG_RSA_PSS_SHA512) {
        const hash = hashNameForAlg(alg);
        const saltLength = hash === 'SHA-512' ? 64 : 32;
        const key = await crypto.subtle.importKey('spki', spki as BufferSource, {name: 'RSA-PSS', hash}, false, ['verify']);
        return crypto.subtle.verify({name: 'RSA-PSS', saltLength}, key, signature as BufferSource, signedData as BufferSource);
    }
    return false;
}

export async function readBoundedUpdateResponse(response: Response, limit: number): Promise<Uint8Array> {
    if (!response.ok) throw new Error('signature_unavailable');
    if (!response.body) throw new Error('signature_unavailable');
    const expected = Number(response.headers.get('content-length')) || 0;
    if (expected > limit) {
        await response.body.cancel();
        throw new Error('signature_too_large');
    }
    const reader = response.body.getReader();
    const chunks: Uint8Array[] = [];
    let length = 0;
    try {
        while (true) {
            const {done, value} = await reader.read();
            if (done) break;
            length += value.length;
            if (length > limit) throw new Error('signature_too_large');
            chunks.push(value);
        }
    } finally {
        await reader.cancel();
    }
    if (!length) throw new Error('signature_unavailable');
    if (expected > 0 && !response.headers.get('content-encoding') && expected !== length) throw new Error('download_size_mismatch');
    const bytes = new Uint8Array(length);
    let offset = 0;
    for (const chunk of chunks) {
        bytes.set(chunk, offset);
        offset += chunk.length;
    }
    return bytes;
}

export async function verifyExecutableSignature(
    executable: Uint8Array,
    trust: UpdateTrustConfig = updateTrust,
    nowMs: number = Date.now(),
): Promise<VerifiedExecutableSignature> {
    const trusted = parseTrustedFingerprints(trust);
    if (!(executable instanceof Uint8Array) || executable.length < FOOTER_SIZE) {
        throw new Error('signature_not_signed');
    }
    const magic = textDecoder.decode(executable.subarray(executable.length - 16));
    if (magic !== APK_SIG_MAGIC) throw new Error('signature_not_signed');

    const view = new DataView(executable.buffer, executable.byteOffset, executable.byteLength);
    const blockSize = readU64LE(view, executable.length - FOOTER_SIZE);
    if (blockSize < FOOTER_SIZE || blockSize > MAX_SIGNING_BLOCK_SIZE) throw new Error('signature_unverified');
    const totalBlockSize = blockSize + 8;
    if (totalBlockSize > executable.length) throw new Error('signature_unverified');

    const payloadSize = executable.length - totalBlockSize;
    const headerSize = readU64LE(view, payloadSize);
    if (headerSize !== blockSize) throw new Error('signature_unverified');

    const pairs = executable.subarray(payloadSize + 8, executable.length - FOOTER_SIZE);
    const pairsView = new DataView(pairs.buffer, pairs.byteOffset, pairs.byteLength);
    let v2Block: Uint8Array | null = null;
    const seenIDs = new Set<number>();
    let pOff = 0;
    while (pOff < pairs.length) {
        if (pairs.length - pOff < 12) throw new Error('signature_unverified');
        const pairLen = readU64LE(pairsView, pOff);
        pOff += 8;
        if (pairLen < 4 || pairLen > pairs.length - pOff) throw new Error('signature_unverified');
        const pairID = readU32LE(pairsView, pOff);
        if (seenIDs.has(pairID)) throw new Error('signature_unverified');
        seenIDs.add(pairID);
        const value = pairs.subarray(pOff + 4, pOff + pairLen);
        pOff += pairLen;
        if (pairID === BLOCK_ID_SCHEME_V2) v2Block = value;
    }
    if (!v2Block || v2Block.length === 0) throw new Error('signature_unverified');

    const v2State = {offset: 0};
    const signersSeq = readLenPrefixed(v2Block, v2State);
    if (v2State.offset !== v2Block.length || signersSeq.length === 0) throw new Error('signature_unverified');

    const payload = executable.subarray(0, payloadSize);
    const signersState = {offset: 0};
    let primary: VerifiedExecutableSignature | null = null;

    while (signersState.offset < signersSeq.length) {
        const signerBytes = readLenPrefixed(signersSeq, signersState);
        const sState = {offset: 0};
        const rawSignedData = readLenPrefixed(signerBytes, sState);
        const sigsSeq = readLenPrefixed(signerBytes, sState);
        const rawPublicKey = readLenPrefixed(signerBytes, sState);
        if (sState.offset !== signerBytes.length) throw new Error('signature_unverified');

        const sdState = {offset: 0};
        const digestsSeq = readLenPrefixed(rawSignedData, sdState);
        const certsSeq = readLenPrefixed(rawSignedData, sdState);
        const attrsSeq = readLenPrefixed(rawSignedData, sdState);
        if (sdState.offset !== rawSignedData.length) throw new Error('signature_unverified');

        // Validate attributes framing.
        const aState = {offset: 0};
        while (aState.offset < attrsSeq.length) {
            const entry = readLenPrefixed(attrsSeq, aState);
            if (entry.length < 4) throw new Error('signature_unverified');
        }

        const digests = new Map<number, Uint8Array>();
        const dState = {offset: 0};
        while (dState.offset < digestsSeq.length) {
            const entry = readLenPrefixed(digestsSeq, dState);
            if (entry.length < 8) throw new Error('signature_unverified');
            const alg = readU32LE(new DataView(entry.buffer, entry.byteOffset, entry.byteLength), 0);
            const eState = {offset: 4};
            const digest = readLenPrefixed(entry, eState);
            if (eState.offset !== entry.length || digest.length === 0 || digests.has(alg)) {
                throw new Error('signature_unverified');
            }
            digests.set(alg, digest);
        }
        if (digests.size === 0) throw new Error('signature_unverified');

        const certs: Uint8Array[] = [];
        const cState = {offset: 0};
        while (cState.offset < certsSeq.length) {
            certs.push(readLenPrefixed(certsSeq, cState));
        }
        if (certs.length === 0) throw new Error('signature_unverified');

        const leafCert = certs[0];
        const parsedLeaf = parseCertificateInfo(leafCert);
        if (!bytesEqual(rawPublicKey, parsedLeaf.spki)) throw new Error('signature_unverified');

        let minNotBefore = parsedLeaf.notBefore;
        let maxNotAfter = parsedLeaf.notAfter;
        for (const certDER of certs) {
            const info = parseCertificateInfo(certDER);
            if (nowMs < info.notBefore || nowMs > info.notAfter) throw new Error('signature_expired');
            if (info.notBefore > minNotBefore) minNotBefore = info.notBefore;
            if (info.notAfter < maxNotAfter) maxNotAfter = info.notAfter;
        }

        const fingerprint = await sha256Hex(leafCert);
        if (trusted.length > 0 && !trusted.includes(fingerprint)) throw new Error('signature_mismatch');

        const sigState = {offset: 0};
        const verifiedAlgs: number[] = [];
        while (sigState.offset < sigsSeq.length) {
            const entry = readLenPrefixed(sigsSeq, sigState);
            if (entry.length < 8) throw new Error('signature_unverified');
            const alg = readU32LE(new DataView(entry.buffer, entry.byteOffset, entry.byteLength), 0);
            const eState = {offset: 4};
            const sigBytes = readLenPrefixed(entry, eState);
            if (eState.offset !== entry.length || sigBytes.length === 0) throw new Error('signature_unverified');
            if (!isSupportedAlg(alg)) continue;
            if (!(await verifySignatureBytes(rawPublicKey, alg, rawSignedData, sigBytes))) {
                throw new Error('signature_unverified');
            }
            const expectedDigest = digests.get(alg);
            if (!expectedDigest) throw new Error('signature_unverified');
            const actualDigest = await computeChunkedDigest(payload, alg);
            if (!bytesEqual(expectedDigest, actualDigest)) throw new Error('signature_unverified');
            verifiedAlgs.push(alg);
        }
        if (verifiedAlgs.length === 0) throw new Error('signature_unverified');

        if (!primary) {
            primary = {
                payloadSize,
                fingerprint,
                notBefore: minNotBefore,
                notAfter: maxNotAfter,
                algorithms: verifiedAlgs,
            };
        }
    }

    if (!primary) throw new Error('signature_unverified');
    return primary;
}
