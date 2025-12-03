// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

import type { KhulnasoftAPI } from '../client';

export abstract class APIResource {
  protected _client: KhulnasoftAPI;

  constructor(client: KhulnasoftAPI) {
    this._client = client;
  }
}
