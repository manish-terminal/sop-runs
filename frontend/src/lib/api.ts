export const BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'https://87arsnsqi7.execute-api.ap-south-1.amazonaws.com';

export async function fetchAPI(endpoint: string, options: RequestInit = {}) {
  const token = typeof window !== 'undefined' ? localStorage.getItem('sessionToken') : null;
  
  const headers: HeadersInit = {
    'Content-Type': 'application/json',
    ...(token ? { 'Authorization': `Bearer ${token}` } : {}),
    ...options.headers,
  };

  const response = await fetch(`${BASE_URL}${endpoint}`, { ...options, headers });
  
  // Handle empty responses (like 204 No Content)
  if (response.status === 204) {
    return null;
  }

  const data = await response.json();
  
  if (!response.ok || !data.success) {
    throw new Error(data.error || 'API Request Failed');
  }
  
  return data.data; 
}
