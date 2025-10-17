import { clsx, type ClassValue } from "clsx"
import { twMerge } from "tailwind-merge"
import manifest from '@/manifest';

const {id: pluginId} = manifest;

function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

const getBaseUrls = (): {pluginApiBaseUrl: string; mattermostApiBaseUrl: string} => {
  const url = new URL(window.location.href);
  const baseUrl = `${url.protocol}//${url.host}`;
  const pluginUrl = `${baseUrl}/plugins/${pluginId}`;
  const pluginApiBaseUrl = `${pluginUrl}/api/v1`;
  const mattermostApiBaseUrl = `${baseUrl}/api/v4`;
  console.log('getBaseUrls', {pluginApiBaseUrl, mattermostApiBaseUrl});

  return {pluginApiBaseUrl, mattermostApiBaseUrl};
};

export {
  cn,
  getBaseUrls,
}