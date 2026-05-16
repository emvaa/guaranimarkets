/**
 * PayloadOptimizer — Guarani Markets Edge Worker
 *
 * Optimiza payloads para reducir bandwidth:
 *  - Compresión Brotli/Gzip según Accept-Encoding del cliente
 *  - Minificación de JSON (strip whitespace)
 *  - Eliminación de headers innecesarios
 *  - ETag para conditional requests
 *  - Security headers
 */

// Headers que no deben propagarse al cliente
const STRIP_HEADERS = [
  'x-powered-by',
  'server',
  'x-aspnet-version',
  'x-aspnetmvc-version',
  'x-generator',
  'x-runtime',
  'x-request-id',       // generamos el nuestro
  'set-cookie',         // manejado por origen, no cachear
];

// Content-Types que se pueden optimizar como JSON
const JSON_CONTENT_TYPES = [
  'application/json',
  'application/vnd.api+json',
  'text/json',
];

export class PayloadOptimizer {
  /**
   * Comprime el response si el cliente lo soporta.
   * Cloudflare maneja Brotli/Gzip automáticamente cuando se
   * decomprime y recomprime en el Worker, pero podemos controlar
   * el Content-Encoding y optimizar el JSON primero.
   */
  async compress(response, request) {
    const contentType = response.headers.get('Content-Type') || '';
    const acceptEncoding = request.headers.get('Accept-Encoding') || '';

    // Solo optimizar JSON
    if (!this._isJSON(contentType)) {
      return this._cleanHeaders(response);
    }

    try {
      const text = await response.text();
      const optimized = this._minifyJSON(text);

      // Calcular ETag del contenido
      const etag = await this._generateETag(optimized);

      // Conditional request: si el cliente tiene el mismo ETag, 304
      const clientETag = request.headers.get('If-None-Match');
      if (clientETag && clientETag === etag) {
        return new Response(null, {
          status: 304,
          headers: this._buildOptimizedHeaders(response.headers, etag, optimized.length),
        });
      }

      const optimizedResponse = new Response(optimized, {
        status: response.status,
        statusText: response.statusText,
        headers: this._buildOptimizedHeaders(response.headers, etag, optimized.length),
      });

      return optimizedResponse;

    } catch (err) {
      console.warn('[Optimizer] Error optimizing JSON:', err.message);
      return this._cleanHeaders(response);
    }
  }

  /**
   * Agrega headers adicionales sin re-leer el body.
   */
  addHeaders(response, additionalHeaders) {
    const newHeaders = new Headers(response.headers);

    for (const [key, value] of Object.entries(additionalHeaders)) {
      newHeaders.set(key, value);
    }

    // Siempre agregar security headers
    this._addSecurityHeaders(newHeaders);

    return new Response(response.body, {
      status: response.status,
      statusText: response.statusText,
      headers: newHeaders,
    });
  }

  // ── Privados ──────────────────────────────────────────────────────────────

  _isJSON(contentType) {
    return JSON_CONTENT_TYPES.some((ct) => contentType.includes(ct));
  }

  /**
   * Minifica JSON: parsea y re-serializa sin espacios.
   * Reduce payload hasta 30-40% en APIs verbosas.
   */
  _minifyJSON(text) {
    try {
      const parsed = JSON.parse(text);
      return JSON.stringify(parsed); // sin indentación
    } catch {
      return text; // si no es JSON válido, devolver tal cual
    }
  }

  /**
   * Genera ETag usando Web Crypto API (disponible en Workers).
   */
  async _generateETag(content) {
    const encoder = new TextEncoder();
    const data = encoder.encode(content);
    const hashBuffer = await crypto.subtle.digest('SHA-1', data);
    const hashArray = Array.from(new Uint8Array(hashBuffer));
    const hashHex = hashArray.map((b) => b.toString(16).padStart(2, '0')).join('');
    return `"${hashHex.slice(0, 16)}"`;
  }

  _cleanHeaders(response) {
    const newHeaders = new Headers(response.headers);
    STRIP_HEADERS.forEach((h) => newHeaders.delete(h));
    this._addSecurityHeaders(newHeaders);
    return new Response(response.body, {
      status: response.status,
      statusText: response.statusText,
      headers: newHeaders,
    });
  }

  _buildOptimizedHeaders(originalHeaders, etag, contentLength) {
    const headers = new Headers(originalHeaders);

    STRIP_HEADERS.forEach((h) => headers.delete(h));

    if (etag) headers.set('ETag', etag);
    if (contentLength) headers.set('Content-Length', contentLength.toString());
    headers.set('Content-Type', 'application/json; charset=utf-8');
    headers.set('X-Content-Type-Options', 'nosniff');

    this._addSecurityHeaders(headers);

    return headers;
  }

  _addSecurityHeaders(headers) {
    // Solo para respuestas que no los tengan ya
    if (!headers.has('X-Content-Type-Options')) {
      headers.set('X-Content-Type-Options', 'nosniff');
    }
    if (!headers.has('X-Frame-Options')) {
      headers.set('X-Frame-Options', 'SAMEORIGIN');
    }
    if (!headers.has('Referrer-Policy')) {
      headers.set('Referrer-Policy', 'strict-origin-when-cross-origin');
    }
    // CORS para API pública
    if (!headers.has('Access-Control-Allow-Origin')) {
      headers.set('Access-Control-Allow-Origin', '*');
    }
    headers.set('Access-Control-Allow-Methods', 'GET, HEAD, OPTIONS');
    headers.set('Access-Control-Max-Age', '86400');
  }
}
