// src/containers/Sidebar/User/ConnectionStatus.tsx
import React, { useEffect, useState } from 'react';

const ConnectionStatus = () => {
  const [isOnline, setIsOnline] = useState(navigator.onLine);

  useEffect(() => {
    const handleOnline = () => setIsOnline(true);
    const handleOffline = () => setIsOnline(false);

    window.addEventListener('online', handleOnline);
    window.addEventListener('offline', handleOffline);

    return () => {
      window.removeEventListener('online', handleOnline);
      window.removeEventListener('offline', handleOffline);
    };
  }, []);

  return (
    <div
      style={{
        color: isOnline ? 'lightgreen' : 'gray',
        fontSize: '12px',
        position: 'absolute',
        bottom: '10px',
        // right: '18px',    // Uncomment if you want to position it on the far right
        right: '48px',
        zIndex: 1000,
      }}
    >
      • {isOnline ? 'Connected' : 'Offline'}
    </div>
  );
};

export default ConnectionStatus;