import {ApiError, qs} from '../src/api/client';

describe('qs', () => {
  it('omits undefined and empty params', () => {
    expect(qs({q: undefined, limit: 20, offset: 0})).toBe('?limit=20&offset=0');
  });

  it('returns empty string when nothing to encode', () => {
    expect(qs({q: undefined})).toBe('');
  });

  it('url-encodes values', () => {
    expect(qs({q: 'a b&c'})).toBe('?q=a%20b%26c');
  });
});

describe('ApiError', () => {
  it('carries status and field errors', () => {
    const err = new ApiError('validation failed', 422, {last_name: 'is required'});
    expect(err.status).toBe(422);
    expect(err.fields?.last_name).toBe('is required');
    expect(err).toBeInstanceOf(Error);
  });
});
