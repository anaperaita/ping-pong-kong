export interface CallbackMapping {
  client_id: string;
  callback_url: string;
}

export interface CallbacksResponse {
  callbacks: CallbackMapping[];
}

export interface CallbackResponse {
  success: boolean;
  callback?: CallbackMapping;
  message?: string;
}

export interface PongService {
  name: string;
  route: string;
  url: string;
}

export interface StatusResponse {
  pong_services: PongService[];
  ping_clients: CallbackMapping[];
}
