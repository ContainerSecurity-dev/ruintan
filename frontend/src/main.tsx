import React from 'react';
import { createRoot } from 'react-dom/client';
import { App } from './App';
import { BridgeProvider, selectBridge } from './bridge';
import './styles.css';

const container = document.getElementById('root');
if (container === null) throw new Error('#root element not found');

const bridge = selectBridge();

createRoot(container).render(
  <React.StrictMode>
    <BridgeProvider bridge={bridge}>
      <App />
    </BridgeProvider>
  </React.StrictMode>,
);
