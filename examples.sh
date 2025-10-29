#!/bin/bash

# Screen Share - Usage Examples

echo "================================"
echo "Screen Share - Usage Examples"
echo "================================"
echo ""

echo "1. Default mode (30 FPS):"
echo "   ./screenshare"
echo ""

echo "2. High quality mode (60 FPS):"
echo "   ./screenshare -fps 60"
echo ""

echo "3. Low bandwidth mode (15 FPS):"
echo "   ./screenshare -fps 15"
echo ""

echo "4. Ultra low bandwidth (10 FPS):"
echo "   ./screenshare -fps 10"
echo ""

echo "5. Show help:"
echo "   ./screenshare -h"
echo ""

echo "================================"
echo "FPS Recommendations:"
echo "================================"
echo "- 10-15 FPS: Low bandwidth, remote access over slow networks"
echo "- 30 FPS:    Balanced, good for most use cases (default)"
echo "- 45-60 FPS: High quality, local network or high-speed connections"
echo ""

echo "Note: FPS is automatically limited to 1-60 range"
