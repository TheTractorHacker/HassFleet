/* HassFleet dashboard. Plain JavaScript, no build step. */
"use strict";

const REPO_URL = "https://github.com/TheTractorHacker/hassfleet-addons";
const ADD_REPO_LINK = "https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=" + encodeURIComponent(REPO_URL);

// Material Design Icons (the set Home Assistant uses).
const P = {
  battery: "M16,20H8V6H16M16.67,4H15V2H9V4H7.33A1.33,1.33 0 0,0 6,5.33V20.67C6,21.4 6.6,22 7.33,22H16.67A1.33,1.33 0 0,0 18,20.67V5.33C18,4.6 17.4,4 16.67,4M15,16H9V19H15V16Z",
  restart: "M12,4C14.1,4 16.1,4.8 17.6,6.3C20.7,9.4 20.7,14.5 17.6,17.6C15.8,19.5 13.3,20.2 10.9,19.9L11.4,17.9C13.1,18.1 14.9,17.5 16.2,16.2C18.5,13.9 18.5,10.1 16.2,7.7C15.1,6.6 13.5,6 12,6V10.6L7,5.6L12,0.6V4M6.3,17.6C3.7,15 3.3,11 5.1,7.9L6.6,9.4C5.5,11.6 5.9,14.4 7.8,16.2C8.3,16.7 8.9,17.1 9.6,17.4L9,19.4C8,19 7.1,18.4 6.3,17.6Z",
  autorenew: "M12,6V9L16,5L12,1V4A8,8 0 0,0 4,12C4,13.57 4.46,15.03 5.24,16.26L6.7,14.8C6.25,13.97 6,13 6,12A6,6 0 0,1 12,6M18.76,7.74L17.3,9.2C17.74,10.04 18,11 18,12A6,6 0 0,1 12,18V15L8,19L12,23V20A8,8 0 0,0 20,12C20,10.43 19.54,8.97 18.76,7.74Z",
  lifebuoy: "M19.79,15.41C20.74,13.24 20.74,10.75 19.79,8.59L17.05,9.83C17.65,11.21 17.65,12.78 17.06,14.17L19.79,15.41M15.42,4.21C13.25,3.26 10.76,3.26 8.59,4.21L9.83,6.94C11.22,6.35 12.79,6.35 14.18,6.95L15.42,4.21M4.21,8.58C3.26,10.76 3.26,13.24 4.21,15.42L6.95,14.17C6.35,12.79 6.35,11.21 6.95,9.82L4.21,8.58M8.59,19.79C10.76,20.74 13.25,20.74 15.42,19.78L14.18,17.05C12.8,17.65 11.22,17.65 9.84,17.06L8.59,19.79M12,2A10,10 0 0,1 22,12A10,10 0 0,1 12,22A10,10 0 0,1 2,12A10,10 0 0,1 12,2M12,8A4,4 0 0,0 8,12A4,4 0 0,0 12,16A4,4 0 0,0 16,12A4,4 0 0,0 12,8Z",
  menu: "M3,6H21V8H3V6M3,11H21V13H3V11M3,16H21V18H3V16Z",
  fleet: "M13,19H14A1,1 0 0,1 15,20H22V22H15A1,1 0 0,1 14,23H10A1,1 0 0,1 9,22H2V20H9A1,1 0 0,1 10,19H11V17H4A1,1 0 0,1 3,16V12A1,1 0 0,1 4,11H20A1,1 0 0,1 21,12V16A1,1 0 0,1 20,17H13V19M4,3H20A1,1 0 0,1 21,4V8A1,1 0 0,1 20,9H4A1,1 0 0,1 3,8V4A1,1 0 0,1 4,3M9,7H10V5H9V7M9,15H10V13H9V15M5,5V7H7V5H5M5,13V15H7V13H5Z",
  update: "M21,10.12H14.22L16.96,7.3C14.23,4.6 9.81,4.5 7.08,7.2C4.35,9.91 4.35,14.28 7.08,17C9.81,19.7 14.23,19.7 16.96,17C18.32,15.65 19,14.08 19,12.1H21C21,14.08 20.12,16.65 18.36,18.39C14.85,21.87 9.15,21.87 5.64,18.39C2.14,14.92 2.11,9.28 5.62,5.81C9.13,2.34 14.76,2.34 18.27,5.81L21,3V10.12M12.5,8V12.25L16,14.33L15.28,15.54L11,13V8H12.5Z",
  wrench: "M22.7,19L13.6,9.9C14.5,7.6 14,4.9 12.1,3C10.1,1 7.1,0.6 4.7,1.7L9,6L6,9L1.6,4.7C0.4,7.1 0.9,10.1 2.9,12.1C4.8,14 7.5,14.5 9.8,13.6L18.9,22.7C19.3,23.1 19.9,23.1 20.3,22.7L22.6,20.4C23.1,20 23.1,19.3 22.7,19Z",
  history: "M13.5,8H12V13L16.28,15.54L17,14.33L13.5,12.25V8M13,3A9,9 0 0,0 4,12H1L4.96,16.03L9,12H6A7,7 0 0,1 13,5A7,7 0 0,1 20,12A7,7 0 0,1 13,19C11.07,19 9.32,18.21 8.06,16.94L6.64,18.36C8.27,20 10.5,21 13,21A9,9 0 0,0 22,12A9,9 0 0,0 13,3",
  cog: "M12,15.5A3.5,3.5 0 0,1 8.5,12A3.5,3.5 0 0,1 12,8.5A3.5,3.5 0 0,1 15.5,12A3.5,3.5 0 0,1 12,15.5M19.43,12.97C19.47,12.65 19.5,12.33 19.5,12C19.5,11.67 19.47,11.34 19.43,11L21.54,9.37C21.73,9.22 21.78,8.95 21.66,8.73L19.66,5.27C19.54,5.05 19.27,4.96 19.05,5.05L16.56,6.05C16.04,5.66 15.5,5.32 14.87,5.07L14.5,2.42C14.46,2.18 14.25,2 14,2H10C9.75,2 9.54,2.18 9.5,2.42L9.13,5.07C8.5,5.32 7.96,5.66 7.44,6.05L4.95,5.05C4.73,4.96 4.46,5.05 4.34,5.27L2.34,8.73C2.21,8.95 2.27,9.22 2.46,9.37L4.57,11C4.53,11.34 4.5,11.67 4.5,12C4.5,12.33 4.53,12.65 4.57,12.97L2.46,14.63C2.27,14.78 2.21,15.05 2.34,15.27L4.34,18.73C4.46,18.95 4.73,19.03 4.95,18.95L7.44,17.94C7.96,18.34 8.5,18.68 9.13,18.93L9.5,21.58C9.54,21.82 9.75,22 10,22H14C14.25,22 14.46,21.82 14.5,21.58L14.87,18.93C15.5,18.67 16.04,18.34 16.56,17.94L19.05,18.95C19.27,19.03 19.54,18.95 19.66,18.73L21.66,15.27C21.78,15.05 21.73,14.78 21.54,14.63L19.43,12.97Z",
  refresh: "M17.65,6.35C16.2,4.9 14.21,4 12,4A8,8 0 0,0 4,12A8,8 0 0,0 12,20C15.73,20 18.84,17.45 19.73,14H17.65C16.83,16.33 14.61,18 12,18A6,6 0 0,1 6,12A6,6 0 0,1 12,6C13.66,6 15.14,6.69 16.22,7.78L13,11H20V4L17.65,6.35Z",
  dots: "M12,16A2,2 0 0,1 14,18A2,2 0 0,1 12,20A2,2 0 0,1 10,18A2,2 0 0,1 12,16M12,10A2,2 0 0,1 14,12A2,2 0 0,1 12,14A2,2 0 0,1 10,12A2,2 0 0,1 12,10M12,4A2,2 0 0,1 14,6A2,2 0 0,1 12,8A2,2 0 0,1 10,6A2,2 0 0,1 12,4Z",
  magnify: "M9.5,3A6.5,6.5 0 0,1 16,9.5C16,11.11 15.41,12.59 14.44,13.73L14.71,14H15.5L20.5,19L19,20.5L14,15.5V14.71L13.73,14.44C12.59,15.41 11.11,16 9.5,16A6.5,6.5 0 0,1 3,9.5A6.5,6.5 0 0,1 9.5,3M9.5,5C7,5 5,7 5,9.5C5,12 7,14 9.5,14C12,14 14,12 14,9.5C14,7 12,5 9.5,5Z",
  plus: "M19,13H13V19H11V13H5V11H11V5H13V11H19V13Z",
  ok: "M12 2C6.5 2 2 6.5 2 12S6.5 22 12 22 22 17.5 22 12 17.5 2 12 2M10 17L5 12L6.41 10.59L10 14.17L17.59 6.58L19 8L10 17Z",
  alert: "M13,13H11V7H13M13,17H11V15H13M12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2Z",
  offline: "M19.8 22.6L17.15 20H6.5Q4.2 20 2.6 18.4T1 14.5Q1 12.58 2.19 11.08 3.38 9.57 5.25 9.15 5.33 8.95 5.4 8.76 5.5 8.57 5.55 8.35L1.4 4.2L2.8 2.8L21.2 21.2M6.5 18H15.15L7.1 9.95Q7.05 10.23 7.03 10.5 7 10.73 7 11H6.5Q5.05 11 4.03 12.03 3 13.05 3 14.5 3 15.95 4.03 17 5.05 18 6.5 18M21.6 18.75L20.15 17.35Q20.58 17 20.79 16.54 21 16.08 21 15.5 21 14.45 20.27 13.73 19.55 13 18.5 13H17V11Q17 8.93 15.54 7.46 14.08 6 12 6 11.33 6 10.7 6.16 10.07 6.33 9.5 6.68L8.05 5.23Q8.93 4.63 9.91 4.31 10.9 4 12 4 14.93 4 16.96 6.04 19 8.07 19 11 20.73 11.2 21.86 12.5 23 13.78 23 15.5 23 16.5 22.63 17.31 22.25 18.15 21.6 18.75Z",
  chip: "M6,4H18V5H21V7H18V9H21V11H18V13H21V15H18V17H21V19H18V20H6V19H3V17H6V15H3V13H6V11H3V9H6V7H3V5H6V4M11,15V18H12V15H11M13,15V18H14V15H13M15,15V18H16V15H15Z",
  pkg: "M21,16.5C21,16.88 20.79,17.21 20.47,17.38L12.57,21.82C12.41,21.94 12.21,22 12,22C11.79,22 11.59,21.94 11.43,21.82L3.53,17.38C3.21,17.21 3,16.88 3,16.5V7.5C3,7.12 3.21,6.79 3.53,6.62L11.43,2.18C11.59,2.06 11.79,2 12,2C12.21,2 12.41,2.06 12.57,2.18L20.47,6.62C20.79,6.79 21,7.12 21,7.5V16.5M12,4.15L10.11,5.22L16,8.61L17.96,7.5L12,4.15M6.04,7.5L12,10.85L13.96,9.75L8.08,6.35L6.04,7.5M5,15.91L11,19.29V12.58L5,9.21V15.91M19,15.91V9.21L13,12.58V19.29L19,15.91Z",
  puzzle: "M20.5,11H19V7C19,5.89 18.1,5 17,5H13V3.5A2.5,2.5 0 0,0 10.5,1A2.5,2.5 0 0,0 8,3.5V5H4A2,2 0 0,0 2,7V10.8H3.5C5,10.8 6.2,12 6.2,13.5C6.2,15 5,16.2 3.5,16.2H2V20A2,2 0 0,0 4,22H7.8V20.5C7.8,19 9,17.8 10.5,17.8C12,17.8 13.2,19 13.2,20.5V22H17A2,2 0 0,0 19,20V16H20.5A2.5,2.5 0 0,0 23,13.5A2.5,2.5 0 0,0 20.5,11Z",
  lan: "M4,1C2.89,1 2,1.89 2,3V7C2,8.11 2.89,9 4,9H1V11H13V9H10C11.11,9 12,8.11 12,7V3C12,1.89 11.11,1 10,1H4M4,3H10V7H4V3M3,13V18L3,20H10V18H5V13H3M14,13C12.89,13 12,13.89 12,15V19C12,20.11 12.89,21 14,21H11V23H23V21H20C21.11,21 22,20.11 22,19V15C22,13.89 21.11,13 20,13H14M14,15H20V19H14V15Z",
  close: "M19,6.41L17.59,5L12,10.59L6.41,5L5,6.41L10.59,12L5,17.59L6.41,19L12,13.41L17.59,19L19,17.59L13.41,12L19,6.41Z",
  copy: "M19,21H8V7H19M19,5H8A2,2 0 0,0 6,7V21A2,2 0 0,0 8,23H19A2,2 0 0,0 21,21V7A2,2 0 0,0 19,5M16,1H4A2,2 0 0,0 2,3V17H4V3H16V1Z",
  open: "M14,3V5H17.59L7.76,14.83L9.17,16.24L19,6.41V10H21V3M19,19H5V5H12V3H5C3.89,3 3,3.9 3,5V19A2,2 0 0,0 5,21H19A2,2 0 0,0 21,19V12H19V19Z",
  backup: "M12,3A9,9 0 0,0 3,12H0L4,16L8,12H5A7,7 0 0,1 12,5A7,7 0 0,1 19,12A7,7 0 0,1 12,19C10.5,19 9.09,18.5 7.94,17.7L6.5,19.14C8.04,20.3 9.94,21 12,21A9,9 0 0,0 21,12A9,9 0 0,0 12,3M14,12A2,2 0 0,0 12,10A2,2 0 0,0 10,12A2,2 0 0,0 12,14A2,2 0 0,0 14,12Z",
  account: "M16,17V19H2V17S2,13 9,13 16,17 16,17M12.5,7.5A3.5,3.5 0 1,0 9,11A3.5,3.5 0 0,0 12.5,7.5M15.94,13A5.32,5.32 0 0,1 18,17V19H22V17S22,13.37 15.94,13M15,4A3.39,3.39 0 0,0 13.07,4.59A5,5 0 0,1 13.07,10.41A3.39,3.39 0 0,0 15,11A3.5,3.5 0 0,0 15,4Z",
  chevron: "M8.59,16.58L13.17,12L8.59,7.41L10,6L16,12L10,18L8.59,16.58Z",
  palette: "M17.5,12A1.5,1.5 0 0,1 16,10.5A1.5,1.5 0 0,1 17.5,9A1.5,1.5 0 0,1 19,10.5A1.5,1.5 0 0,1 17.5,12M14.5,8A1.5,1.5 0 0,1 13,6.5A1.5,1.5 0 0,1 14.5,5A1.5,1.5 0 0,1 16,6.5A1.5,1.5 0 0,1 14.5,8M9.5,8A1.5,1.5 0 0,1 8,6.5A1.5,1.5 0 0,1 9.5,5A1.5,1.5 0 0,1 11,6.5A1.5,1.5 0 0,1 9.5,8M6.5,12A1.5,1.5 0 0,1 5,10.5A1.5,1.5 0 0,1 6.5,9A1.5,1.5 0 0,1 8,10.5A1.5,1.5 0 0,1 6.5,12M12,3A9,9 0 0,0 3,12A9,9 0 0,0 12,21A1.5,1.5 0 0,0 13.5,19.5C13.5,19.11 13.35,18.76 13.11,18.5C12.88,18.23 12.73,17.88 12.73,17.5A1.5,1.5 0 0,1 14.23,16H16A5,5 0 0,0 21,11C21,6.58 16.97,3 12,3Z",
  star: "M12,17.27L18.18,21L16.54,14.64L21.5,10.25L14.91,9.68L12,3.5L9.09,9.68L2.5,10.25L7.45,14.64L5.82,21L12,17.27Z",
  person: "M12,4A4,4 0 0,1 16,8A4,4 0 0,1 12,12A4,4 0 0,1 8,8A4,4 0 0,1 12,4M12,14C16.42,14 20,15.79 20,18V20H4V18C4,15.79 7.58,14 12,14Z",
  folder: "M10,4H4C2.89,4 2,4.89 2,6V18A2,2 0 0,0 4,20H20A2,2 0 0,0 22,18V8C22,6.89 21.1,6 20,6H12L10,4Z",
  link: "M3.9,12C3.9,10.29 5.29,8.9 7,8.9H11V7H7A5,5 0 0,0 2,12A5,5 0 0,0 7,17H11V15.1H7C5.29,15.1 3.9,13.71 3.9,12M8,13H16V11H8V13M17,7H13V8.9H17C18.71,8.9 20.1,10.29 20.1,12C20.1,13.71 18.71,15.1 17,15.1H13V17H17A5,5 0 0,0 22,12A5,5 0 0,0 17,7Z",
  key: "M7,14A2,2 0 0,1 5,12A2,2 0 0,1 7,10A2,2 0 0,1 9,12A2,2 0 0,1 7,14M12.65,10C11.83,7.67 9.61,6 7,6A6,6 0 0,0 1,12A6,6 0 0,0 7,18C9.61,18 11.83,16.33 12.65,14H17V18H21V14H23V10H12.65Z",
  bell: "M21,19V20H3V19L5,17V11C5,7.9 7.03,5.17 10,4.29C10,4.19 10,4.1 10,4A2,2 0 0,1 12,2A2,2 0 0,1 14,4C14,4.1 14,4.19 14,4.29C16.97,5.17 19,7.9 19,11V17L21,19M14,21A2,2 0 0,1 12,23A2,2 0 0,1 10,21",
  shield: "M12,1L3,5V11C3,16.55 6.84,21.74 12,23C17.16,21.74 21,16.55 21,11V5L12,1M10,17L6,13L7.41,11.59L10,14.17L16.59,7.58L18,9L10,17Z",
  download: "M5,20H19V18H5M19,9H15V3H9V9H5L12,16L19,9Z",
  check: "M21,7L9,19L3.5,13.5L4.91,12.09L9,16.17L19.59,5.59L21,7Z",
  back: "M20,11V13H8L13.5,18.5L12.08,19.92L4.16,12L12.08,4.08L13.5,5.5L8,11H20Z",
  pencil: "M20.71,7.04C21.1,6.65 21.1,6 20.71,5.63L18.37,3.29C18,2.9 17.35,2.9 16.96,3.29L15.12,5.12L18.87,8.87M3,17.25V21H6.75L17.81,9.93L14.06,6.18L3,17.25Z",
  info: "M11,9H13V7H11M12,20C7.59,20 4,16.41 4,12C4,7.59 7.59,4 12,4C16.41,4 20,7.59 20,12C20,16.41 16.41,20 12,20M12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2M11,17H13V11H11V17Z",
  sun: "M12,7A5,5 0 0,1 17,12A5,5 0 0,1 12,17A5,5 0 0,1 7,12A5,5 0 0,1 12,7M12,9A3,3 0 0,0 9,12A3,3 0 0,0 12,15A3,3 0 0,0 15,12A3,3 0 0,0 12,9M12,2L14.39,5.42C13.65,5.15 12.84,5 12,5C11.16,5 10.35,5.15 9.61,5.42L12,2M3.34,7L7.5,6.65C6.9,7.16 6.36,7.78 5.94,8.5C5.5,9.24 5.25,10 5.11,10.79L3.34,7M3.36,17L5.12,13.23C5.26,14 5.53,14.78 5.95,15.5C6.37,16.24 6.91,16.86 7.5,17.37L3.36,17M20.65,7L18.88,10.79C18.74,10 18.47,9.23 18.05,8.5C17.63,7.78 17.1,7.15 16.5,6.64L20.65,7M20.64,17L16.5,17.36C17.09,16.85 17.62,16.22 18.04,15.5C18.46,14.77 18.73,14 18.87,13.21L20.64,17M12,22L9.59,18.56C10.33,18.83 11.14,19 12,19C12.82,19 13.63,18.83 14.37,18.56L12,22Z",
  moon: "M17.75,4.09L15.22,6.03L16.13,9.09L13.5,7.28L10.87,9.09L11.78,6.03L9.25,4.09L12.44,4L13.5,1L14.56,4L17.75,4.09M21.25,11L19.61,12.25L20.2,14.23L18.5,13.06L16.8,14.23L17.39,12.25L15.75,11L17.81,10.95L18.5,9L19.19,10.95L21.25,11M18.97,15.95C19.8,15.87 20.69,17.05 20.16,17.8C19.84,18.25 19.5,18.67 19.08,19.07C15.17,23 8.84,23 4.94,19.07C1.03,15.17 1.03,8.83 4.94,4.93C5.34,4.53 5.76,4.17 6.21,3.85C6.96,3.32 8.14,4.21 8.06,5.04C7.79,7.9 8.75,10.87 10.95,13.06C13.14,15.26 16.1,16.22 18.97,15.95M17.33,17.97C14.5,17.81 11.7,16.64 9.53,14.5C7.36,12.31 6.2,9.5 6.04,6.68C3.23,9.82 3.34,14.64 6.35,17.66C9.37,20.67 14.19,20.78 17.33,17.97Z",
  eye: "M12,9A3,3 0 0,0 9,12A3,3 0 0,0 12,15A3,3 0 0,0 15,12A3,3 0 0,0 12,9M12,17A5,5 0 0,1 7,12A5,5 0 0,1 12,7A5,5 0 0,1 17,12A5,5 0 0,1 12,17M12,4.5C7,4.5 2.73,7.61 1,12C2.73,16.39 7,19.5 12,19.5C17,19.5 21.27,16.39 23,12C21.27,7.61 17,4.5 12,4.5Z",
  mail: "M22 6C22 4.9 21.1 4 20 4H4C2.9 4 2 4.9 2 6V18C2 19.1 2.9 20 4 20H20C21.1 20 22 19.1 22 18V6M20 6L12 11L4 6H20M20 18H4V8L12 13L20 8V18Z",
  arrow: "M4,11V13H16L10.5,18.5L11.92,19.92L19.84,12L11.92,4.08L10.5,5.5L16,11H4Z",
  up: "M13,20H11V8L5.5,13.5L4.08,12.08L12,4.16L19.92,12.08L18.5,13.5L13,8V20Z",
  auto: "M12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2M12,4A8,8 0 0,1 20,12A8,8 0 0,1 12,20V4Z",
  logout: "M17 7L15.59 8.41L18.17 11H8V13H18.17L15.59 15.58L17 17L22 12M4 5H12V3H4C2.9 3 2 3.9 2 5V19C2 20.1 2.9 21 4 21H12V19H4V5Z",
};
const ic = (name, cls = "") => `<svg class="i ${cls}" viewBox="0 0 24 24" aria-hidden="true"><path d="${P[name]}"/></svg>`;

const esc = (v) => String(v ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const $ = (sel, root = document) => root.querySelector(sel);
const app = () => document.getElementById("app");

const sentence = (s) => s.charAt(0).toUpperCase() + s.slice(1);

async function api(method, path, body, poll = false) {
  const opts = { method, headers: { "X-HassFleet": "1" }, credentials: "same-origin" };
  if (poll) opts.headers["X-HassFleet-Poll"] = "1";
  if (body !== undefined) {
    opts.headers["Content-Type"] = "application/json";
    opts.body = JSON.stringify(body);
  }
  const res = await fetch(path, opts);
  let data = null;
  try { data = await res.json(); } catch (_) { /* empty */ }
  if (!res.ok) {
    if (res.status === 401 && S.me && S.me.logged_in && !path.startsWith("/api/login")) {
      S.me.logged_in = false;
      closeDialog(); // also stops what a dialog keeps asking for
      render();
    }
    const msg = (data && data.error) || `Request failed (${res.status})`;
    const err = new Error(sentence(msg));
    // Accounts without a password confirm a sensitive step at the provider.
    if (res.status === 403 && data && data.sso_confirm) { confirmWithSSO(data.sso_confirm); err.message = "Confirm it's you first"; }
    throw err;
  }
  return data;
}

function toast(msg) {
  document.querySelectorAll(".toast").forEach((t) => t.remove());
  const t = document.createElement("div");
  t.className = "toast";
  t.setAttribute("role", "status");
  t.textContent = msg;
  document.body.appendChild(t);
  setTimeout(() => t.remove(), Math.min(12000, Math.max(4000, msg.length * 60)));
}

// dayText is a day in a sentence: "today", "3 days ago".
function dayText(iso) {
  const day = (d) => new Date(d.getFullYear(), d.getMonth(), d.getDate(), 12).getTime();
  const days = Math.round((day(new Date()) - day(new Date(iso))) / 86400000);
  return days <= 0 ? "today" : days === 1 ? "yesterday" : `${days} days ago`;
}

function ago(iso) {
  if (!iso) return "";
  const s = (Date.now() - new Date(iso).getTime()) / 1000;
  if (s < 60) return "just now";
  if (s < 3600) return `${Math.floor(s / 60)} min ago`;
  const d = new Date(iso);
  const today = new Date();
  const hm = d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
  if (d.toDateString() === today.toDateString()) return `Today ${hm}`;
  const y = new Date(today); y.setDate(today.getDate() - 1);
  if (d.toDateString() === y.toDateString()) return `Yesterday ${hm}`;
  const days = Math.floor(s / 86400);
  return days < 30 ? `${days} days ago` : d.toLocaleDateString();
}

// navigator.clipboard only exists on HTTPS and localhost; HassFleet is often
// opened over plain http://<ip>:8080, so fall back to a hidden textarea.
async function copyText(text, fallbackEl) {
  if (navigator.clipboard && window.isSecureContext) {
    try { await navigator.clipboard.writeText(text); return toast("Copied"); } catch (_) { /* try the fallback */ }
  }
  const ta = document.createElement("textarea");
  ta.value = text;
  ta.setAttribute("readonly", "");
  ta.style.cssText = "position:fixed;top:0;left:0;width:1px;height:1px;opacity:0";
  document.body.appendChild(ta);
  ta.select();
  let ok = false;
  try { ok = document.execCommand("copy"); } catch (_) { ok = false; }
  ta.remove();
  if (ok) return toast("Copied");
  if (fallbackEl) {
    const r = document.createRange();
    r.selectNodeContents(fallbackEl);
    const sel = getSelection(); sel.removeAllRanges(); sel.addRange(r);
  }
  toast("Press Ctrl+C to copy the selected text");
}

// ---- theme ------------------------------------------------------------------
const THEME_LABEL = { auto: "Follow system", light: "Light", dark: "Dark" };
const THEME_ICON = { auto: "auto", light: "sun", dark: "moon" };
function getTheme() { try { return localStorage.getItem("hf-theme") || "auto"; } catch (_) { return "auto"; } }
function setTheme(t) {
  try { if (t === "auto") localStorage.removeItem("hf-theme"); else localStorage.setItem("hf-theme", t); } catch (_) { /* not saved */ }
  if (t === "auto") document.documentElement.removeAttribute("data-theme");
  else document.documentElement.setAttribute("data-theme", t);
}

function isLoopback(addr) {
  const host = String(addr || "").replace(/^https?:\/\//i, "").replace(/:\d+$/, "").replace(/^\[|\]$/g, "").toLowerCase();
  return host === "localhost" || host === "::1" || host.startsWith("127.");
}

// ---- state --------------------------------------------------------------

const S = {
  me: null,
  instances: [],
  filters: {},         // search boxes, by page
  tile: "",            // the count picked on the overview
  showAll: {},         // long lists that were asked for in full
  open: new Set(),     // folded parts that are open
  jump: "",            // the part of a home's page to show
  pickedUpdates: {},   // instanceId -> Set(entity_id) the user unticked
  backupFirst: true,
  events: [],
  groups: [],          // the customers
  users: null,
  settings: null,
};

const MODE_LABEL = { app: "Connector app", docker: "Docker connector", direct: "Direct" };

function route() {
  const h = location.hash.replace(/^#\/?/, "");
  if (h.startsWith("instance/")) { S.detailId = decodeURIComponent(h.slice(9)); return "instance"; }
  if (h.startsWith("invite/")) { S.inviteToken = h.slice(7); return "invite"; }
  S.settingsTab = "";
  if (h === "users") { history.replaceState(null, "", "#/settings/people"); S.settingsTab = "people"; return "settings"; }
  if (h.startsWith("settings/")) {
    const tab = h.slice(9);
    if (settingsFor().some((x) => x.id === tab)) S.settingsTab = tab;
    return "settings";
  }
  if (!isCustomer() && (h === "customers" || h.startsWith("customers/"))) {
    const [id, sub] = h.slice(10).split("/");
    S.custId = decodeURIComponent(id || "");
    S.custPreview = sub === "preview" && isAdmin();
    return S.custId ? "customer" : "customers";
  }
  const pages = isCustomer() ? ["fleet", "updates", "activity", "settings"] : ["fleet", "updates", "repairs", "activity", "settings"];
  return pages.includes(h) ? h : "fleet";
}

// The address to open a home's own Home Assistant, if one is known:
// the one set by hand, then what Home Assistant reports about itself.
function haURL(i) {
  // A customer's people open their homes through HassFleet only.
  if (isCustomer()) return "";
  const st = i.status || {};
  for (const u of [i.open_url, st.external_url, st.remote_url, st.internal_url, i.url, st.local_url]) if (u && /^https?:\/\//i.test(u)) return u.replace(/\/+$/, "");
  return "";
}
function autoURL(i) { return haURL({ ...i, open_url: "" }); }

async function addressDialog(i) {
  const auto = autoURL(i);
  const d = openDialog("Home Assistant address", `
    <p class="muted" style="margin-top:0">The address you use to open ${esc(i.name)} in a browser. HassFleet uses it for <b>Open Home Assistant</b> and the links in Repairs.</p>
    <div class="field"><label for="oa">Address</label><input id="oa" type="url" maxlength="300" placeholder="${esc(auto || "https://….ui.nabu.casa or http://192.168.1.10:8123")}" value="${esc(i.open_url || "")}"></div>
    <p class="muted">${auto ? `Leave it empty to use <span class="mono">${esc(auto)}</span>, which Home Assistant reports.` : "Home Assistant does not report an address. Set one under Settings › System › Network there, or enter it here."}</p>`,
    `<button class="btn plain" data-r="0">Cancel</button><button class="btn filled" data-r="1">Save</button>`);
  $("#oa").focus();
  d.el.addEventListener("click", async (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r !== "1") return closeDialog();
    try {
      await api("PATCH", `/api/instances/${i.id}`, { open_url: $("#oa").value.trim() });
      closeDialog(); toast("Address saved"); refreshAll();
    } catch (err) { toast(err.message); }
  });
}
// tokenDialog replaces the access token of a direct instance, and its address.
async function tokenDialog(i) {
  const d = openDialog("Address and token", `
    <p class="muted" style="margin-top:0">HassFleet connects to ${esc(i.name)} with a long-lived access token. Use one of an <b>administrator</b>: Home Assistant only shows repairs and logs to an administrator.</p>
    <ol class="steps"><li><div>Log in to that Home Assistant as an administrator.</div></li>
      <li><div>Open your profile › <b>Security</b> › <b>Long-lived access tokens</b> and create a token.</div></li>
      <li><div>Paste it below. HassFleet checks it before saving it, and you can delete the old token in Home Assistant afterwards.</div></li></ol>
    <div class="field"><label for="tu">Address</label><input id="tu" type="url" value="${esc(i.url || "")}" spellcheck="false" autocomplete="off"><span class="hint">Change it when Home Assistant moved or the address redirects. A change needs a token too.</span></div>
    <div class="field"><label for="tk">New long-lived access token</label><textarea id="tk" spellcheck="false" autocomplete="off"></textarea><span class="hint">Stored encrypted.</span></div>`,
    `<button class="btn plain" data-r="0">Cancel</button><button class="btn filled" data-r="1">Save</button>`);
  $("#tk").focus();
  d.el.addEventListener("click", async (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r !== "1") return closeDialog();
    b.disabled = true; b.textContent = "Checking…";
    try {
      const url = $("#tu").value.trim();
      await api("PUT", `/api/instances/${i.id}/token`, { token: $("#tk").value.trim(), url: url === i.url ? "" : url, was: i.url });
      closeDialog(); toast("Saved. HassFleet now connects with it."); refreshAll();
    } catch (err) { toast(err.message); b.disabled = false; b.textContent = "Save"; }
  });
}

// ---- restart ------------------------------------------------------------------------

const RESTART = {
  core: { icon: "restart", title: "Restart Home Assistant", text: "Checks the configuration first. Automations stop for about a minute.", ok: "Restart",
    confirm: "Home Assistant checks its configuration and restarts. Automations stop for about a minute. HassFleet waits until it is back and tells you." },
  safe_mode: { icon: "lifebuoy", title: "Restart in safe mode", text: "Without custom integrations and themes, to find out what breaks.", ok: "Restart in safe mode",
    confirm: "Home Assistant restarts without custom integrations, custom cards and themes. Restart it normally afterwards to get them back." },
  host: { icon: "autorenew", title: "Reboot the machine", text: "Restarts the whole device with all apps. A few minutes.", ok: "Reboot",
    confirm: "The whole machine restarts, with Home Assistant and all apps. HassFleet checks the configuration first, waits until it is back and tells you." },
};
const RESTARTING = { core: "Restarting Home Assistant", safe_mode: "Restarting in safe mode", host: "Rebooting the machine" };
const canReboot = (i) => i.status && ["Home Assistant OS", "Supervised"].includes(i.status.install_type);
// A backup waits or runs, or Home Assistant is busy with a backup or restore.
const backupRunning = (i) => !!(i.backing_up || (!i.not_running && i.status && i.status.backup.busy));
const canRestartNow = (i) => !isCustomer() && can(i, "update") && i.online && i.status && !i.restarting && !i.updating && !backupRunning(i);
const COPY_CUT = "HassFleet is copying a backup, which a restart cuts off.";

// pickSearch is a search box above a long list of homes to tick.
const pickSearch = (list) => list.length > 8 ? `<label class="fbox">${ic("magnify", "s")}<input type="search" data-dfilter placeholder="Search homes" aria-label="Search homes"></label>` : "";

// restartDialog asks what to restart. With one instance it restarts that
// one; with more it asks which, and restarts them one after another.
function restartDialog(list) {
  const one = list.length === 1;
  const kinds = ["core", "safe_mode"].concat(list.some(canReboot) ? ["host"] : []);
  const row = (k) => `<button class="li click" data-k="${k}"><span class="avatar-ic blue">${ic(RESTART[k].icon)}</span><span class="txt"><span class="t1" style="display:block">${RESTART[k].title}</span><span class="t2" style="display:block">${RESTART[k].text}</span></span><span class="chev">${ic("chevron")}</span></button>`;
  const d = openDialog(one ? `Restart ${esc(list[0].name)}` : "Restart homes", `
    <div class="opts">${kinds.filter((k) => k !== "host").map(row).join("")}${kinds.includes("host") ? `<div class="sechead">Machine</div>${row("host")}` : ""}</div>`, "");
  d.body.classList.add("flush");
  d.el.addEventListener("click", (e) => {
    const b = e.target.closest("[data-k]");
    if (b) one ? restartConfirm(list[0], b.dataset.k) : restartPick(list, b.dataset.k);
  });
}

function restartConfirm(i, kind) {
  const r = RESTART[kind];
  const d = openDialog(`${esc(r.ok)} ${esc(i.name)}?`, `<p style="margin-top:0">${r.confirm}</p>${i.copying ? `<p class="warn-text">${COPY_CUT}</p>` : ""}`,
    `<button class="btn plain" data-r="0">Cancel</button><button class="btn filled" data-r="1">${esc(r.ok)}</button>`);
  d.el.addEventListener("click", async (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r !== "1") return closeDialog();
    b.disabled = true; b.textContent = kind === "host" ? "Checking…" : "Asking…";
    try {
      await api("POST", `/api/instances/${i.id}/restart`, { kind });
      closeDialog(); toast(`${RESTARTING[kind]} on ${i.name}. HassFleet tells you when it is back.`); refreshAll();
    } catch (err) { closeDialog(); toast(err.message); }
  });
}

function restartPick(list, kind) {
  const r = RESTART[kind];
  const ok = (i) => canRestartNow(i) && (kind !== "host" || canReboot(i));
  const why = (i) => !i.online ? "offline" : i.restarting ? "already restarting" : i.updating ? "updating" : backupRunning(i) ? "busy with a backup" : kind === "host" && !canReboot(i) ? "cannot reboot from Home Assistant" : "";
  const d = openDialog(esc(r.title), `
    <p style="margin-top:0">${r.confirm} HassFleet does them <b>one at a time</b>: the next starts when the one before is back, and if one does not come back it stops.</p>
    ${pickSearch(list)}<div class="picks">${list.map((i) => `<label class="li short" data-name="${esc(`${i.name} ${groupName(i.group)}`.toLowerCase())}"><input type="checkbox" value="${esc(i.id)}" ${ok(i) ? "checked" : "disabled"}><span class="txt"><span class="t1" style="display:block">${esc(i.name)}</span>${ok(i) ? (i.copying ? `<span class="t2 warn-text" style="display:block">${COPY_CUT}</span>` : "") : `<span class="t2" style="display:block">${esc(why(i))}</span>`}</span></label>`).join("")}</div>`,
    `<button class="btn plain" data-r="0">Cancel</button><button class="btn filled" data-r="1"></button>`);
  const go = d.actions.querySelector('[data-r="1"]');
  const sync = () => { const n = d.body.querySelectorAll("input:checked").length; go.disabled = !n; go.textContent = n > 1 ? `${r.ok} ${n} one by one` : `${r.ok}${n ? " 1" : ""}`; };
  sync();
  d.body.addEventListener("change", sync);
  d.el.addEventListener("click", async (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r !== "1") return closeDialog();
    const ids = [...d.body.querySelectorAll("input:checked")].map((x) => x.value);
    b.disabled = true;
    try {
      await api("POST", "/api/restart", { kind, ids });
      closeDialog(); toast(`${RESTARTING[kind]} on ${plural(ids.length, "home")}, one at a time. See Activity for how it went.`); refreshAll();
    } catch (err) { closeDialog(); toast(err.message); }
  });
}

function restartBanner(i) {
  const r = i.restarting;
  if (!r) return "";
  const t = r.queued ? "Waiting to restart…" : `${RESTARTING[r.kind] || "Restarting"}…`;
  const sub = r.queued ? "It restarts when the home before it is back." : `Asked ${esc(ago(r.since))} · HassFleet waits until it is running again`;
  return `<div class="state-bar">${ic("autorenew")}<div><div class="t1">${t}</div><div class="muted">${sub}</div></div></div>`;
}

// notRunningBanner: it answers, but Home Assistant is starting, stopping or
// stuck, so what the page shows is from before.
function notRunningBanner(i) {
  if (!i.not_running || i.restarting || !i.status) return "";
  const sub = i.status.not_running ? "Updates, backups and devices show once it is running." : `What you see was read ${esc(ago(i.status.checked_at))}.`;
  return `<div class="state-bar">${ic("autorenew")}<div><div class="t1">Home Assistant is not running yet</div><div class="muted">It answers, but is still starting or stopping. ${sub}</div></div></div>`;
}

// ---- backups ----------------------------------------------------------------------

const BACKUP = {
  auto: { title: "Like the automatic backups", text: "Same contents, locations and encryption key as set in Home Assistant." },
  core: { title: "Home Assistant only", text: "Settings and history, without apps and media. Quicker." },
};
const canBackupNow = (i) => can(i, "update") && i.online && !i.not_running && i.status && i.status.backup.available && !i.status.backup.busy && !i.backing_up && !i.restarting && !i.updating;
const backupWhy = (i) => !i.online ? "offline" : i.not_running ? "not running yet" : !i.status || !i.status.backup.available ? "cannot make backups from here" : i.backing_up || i.status.backup.busy ? "already making a backup" : i.restarting ? "restarting" : i.updating ? "updating" : "";
const copiesHint = (i) => i.mode === "docker"
  ? "First allow it on the home: give the connector container HASSFLEET_BACKUP_COPIES=true."
  : "First allow it on the home: turn on Allow backup copies in the HassFleet Connector app's configuration there.";
function keepText() {
  const n = S.settings && S.settings.keep_copies;
  return !n ? "the newest few" : n === 1 ? "only the newest" : `the newest ${n}`;
}
function sizeText(n) {
  if (n >= 1 << 30) return `${(n / (1 << 30)).toFixed(1)} GB`;
  if (n >= 1 << 20) return `${Math.round(n / (1 << 20))} MB`;
  if (n >= 1024) return `${Math.round(n / 1024)} kB`;
  return `${n} bytes`;
}

// noCopyWhy says why no copy in HassFleet can be asked for with a backup of
// these instances, or "". The server refuses it the same way.
function noCopyWhy(sel) {
  if (!sel.length) return "Choose a home first.";
  const names = (l) => l.map((i) => i.name).join(", ");
  const denied = sel.filter((i) => !can(i, "manage") && !i.copy_backups);
  if (denied.length) return `Only someone who manages ${names(denied)} can have HassFleet keep a copy of its backups.`;
  const off = sel.filter((i) => !i.copies_allowed);
  if (off.length) return `${sel.length > 1 ? `Copies are not allowed on ${names(off)}. ` : ""}${copiesHint(off[0])}`;
  return "";
}

// backupDialog asks what to back up. With one instance it backs up that one;
// with more it asks which, and backs them up one after another.
function backupDialog(list) {
  if (!list.length) return toast("None of the homes can make backups from here.");
  const one = list.length === 1;
  const ok = (i) => canBackupNow(i);
  const d = openDialog(one ? `Back up ${esc(list[0].name)}` : "Back up homes", `
    ${Object.entries(BACKUP).map(([k, b], n) => `<label class="radio"><input type="radio" name="bk" value="${k}" ${n ? "" : "checked"}><span><span class="t1">${b.title}</span><span class="muted">${b.text}</span></span></label>`).join("")}
    ${one ? "" : `<div class="sub">Homes</div>${pickSearch(list)}<div class="picks">${list.map((i) => `<label class="li short" data-name="${esc(`${i.name} ${groupName(i.group)}`.toLowerCase())}"><input type="checkbox" name="inst" value="${esc(i.id)}" ${ok(i) ? "checked" : "disabled"}><span class="txt"><span class="t1" style="display:block">${esc(i.name)}</span>${ok(i) ? "" : `<span class="t2" style="display:block">${esc(backupWhy(i))}</span>`}</span></label>`).join("")}</div>`}
    <label class="check" ${isCustomer() ? "hidden" : ""}><input type="checkbox" id="bk-copy">Also keep a copy in HassFleet</label>
    <p class="muted small" id="bk-copy-why" ${isCustomer() ? "hidden" : ""}></p>
    ${one ? "" : `<p class="muted small">HassFleet does them <b>one at a time</b>. If one fails, the next still goes ahead.</p>`}`,
    `<button class="btn plain" data-r="0">Cancel</button><button class="btn filled" data-r="1">Back up</button>`);
  const go = d.actions.querySelector('[data-r="1"]');
  const box = d.body.querySelector("#bk-copy");
  const sync = () => {
    const ids = [...d.body.querySelectorAll("input[name=inst]:checked")].map((x) => x.value);
    const sel = one ? list : list.filter((i) => ids.includes(i.id));
    const why = noCopyWhy(sel);
    box.disabled = !!why;
    if (why) box.checked = false;
    d.body.querySelector("#bk-copy-why").textContent = why || "An encrypted backup stays encrypted with the home's backup key: HassFleet cannot open it, so keep that key.";
    if (one) return;
    const n = sel.length;
    go.disabled = !n; go.textContent = n > 1 ? `Back up ${n} one by one` : "Back up";
  };
  sync();
  d.body.addEventListener("change", sync);
  d.el.addEventListener("click", async (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r !== "1") return closeDialog();
    const kind = d.body.querySelector("input[name=bk]:checked").value;
    const copy = $("#bk-copy").checked;
    b.disabled = true; b.textContent = "Asking…";
    try {
      if (one) {
        await api("POST", `/api/instances/${list[0].id}/backup`, { kind, copy });
        toast(`Making a backup of ${list[0].name}. Activity tells you when it is done.`);
      } else {
        const ids = [...d.body.querySelectorAll("input[name=inst]:checked")].map((x) => x.value);
        await api("POST", "/api/backup", { kind, copy, ids });
        toast(`Backing up ${plural(ids.length, "home")}, one at a time. See Activity for how it went.`);
      }
      closeDialog(); refreshAll();
    } catch (err) { closeDialog(); toast(err.message); }
  });
}

function backupBanner(i) {
  const b = i.backing_up;
  if (!b) return "";
  const t = b.queued ? "Waiting to back up…" : "Making a backup…";
  const sub = b.queued ? "It starts when the home before it is done." : `Started ${esc(ago(b.since))} · ${esc(BACKUP[b.kind] ? BACKUP[b.kind].title.toLowerCase() : "")}${b.copy ? " · a copy follows" : ""}`;
  return `<div class="state-bar">${ic("backup")}<div><div class="t1">${t}</div><div class="muted">${sub}</div></div></div>`;
}

// ---- health -----------------------------------------------------------------------

const DISK_FULL = 90, BATTERY_LOW = 20;
function diskPct(i) {
  const h = i.status && i.status.host;
  return h && h.disk_total ? Math.min(100, Math.round((h.disk_used / h.disk_total) * 100)) : null;
}
// healthSummary: a short word on disk, devices and batteries, or null when
// HassFleet knows none of them.
function healthSummary(i) {
  const st = i.status;
  if (!st) return null;
  const h = st.health, disk = diskPct(i);
  if (!h && disk === null) return null;
  const parts = [];
  let level = "ok";
  if (disk !== null && disk >= DISK_FULL) { parts.push(`Disk ${disk}%`); level = "bad"; }
  else if (disk !== null && disk >= 80) { parts.push(`Disk ${disk}%`); level = "warn"; }
  const down = h ? h.unavailable.length : 0, low = h ? h.low_battery.length : 0;
  if (down) { parts.push(`${down} device${down === 1 ? "" : "s"}`); if (level === "ok") level = "warn"; }
  if (low) { parts.push(`${low} batter${low === 1 ? "y" : "ies"}`); if (level === "ok") level = "warn"; }
  return { level, text: parts.length ? parts.join(" · ") : "Good" };
}
function meterRow(label, text, pct, warnAt) {
  const lvl = pct >= DISK_FULL ? "high" : warnAt && pct >= warnAt ? "mid" : "";
  return [label, `<span class="${lvl === "high" ? "err-text" : lvl === "mid" ? "warn-text" : ""}">${text}</span><div class="meter ${lvl}"><span style="width:${pct}%"></span></div>`];
}

function healthCard(i) {
  const st = i.status;
  if (!st) return kvCard("Health", []);
  const h = st.health, host = st.host, s = h && h.stats;
  const rows = [];
  if (host && host.disk_total) {
    const pct = diskPct(i);
    rows.push(meterRow("Disk", `${gb(host.disk_used)} of ${gb(host.disk_total)} used (${pct}%)`, pct, 80));
  }
  if (s) {
    const mp = Math.round(s.memory_percent);
    rows.push(meterRow("Memory", `${gb(s.memory_used / 1024)} of ${gb(s.memory_limit / 1024)} used by Home Assistant (${mp}%)`, mp, 80));
    const cp = Math.min(100, Math.round(s.cpu_percent));
    rows.push(meterRow("Processor", `${cp}% used by Home Assistant`, cp, 80));
  }
  const body = rows.map(([k, v]) => `<div class="k">${k}</div><div>${v}</div>`).join("");
  let lists = "";
  const old = !h && i.mode !== "direct";
  if (h) {
    const shown = 6;
    const more = (n) => n > shown ? `<div class="empty">and ${n - shown} more</div>` : "";
    if (h.unavailable.length) lists += `<div class="sub">Devices not responding (${h.unavailable.length})</div>` + h.unavailable.slice(0, shown).map((d) =>
      `<div class="li short"><span class="avatar-ic red">${ic("offline")}</span><div class="txt"><div class="t1">${esc(d.name)}</div><div class="t2">${[d.integration, d.since && !d.since.startsWith("0001") ? `since ${ago(d.since).replace(/ ago$/, "")}` : ""].filter(Boolean).map(esc).join(" · ")}</div></div></div>`).join("") + more(h.unavailable.length);
    if (h.low_battery.length) lists += `<div class="sub">Batteries low (${h.low_battery.length})</div>` + h.low_battery.slice(0, shown).map((b) =>
      `<div class="li short"><span class="avatar-ic ${b.level >= 0 && b.level <= 10 || b.level < 0 ? "red" : ""}">${ic("battery")}</span><div class="txt"><div class="t1">${esc(b.name)}</div><div class="t2">${[b.level >= 0 ? `${b.level}%` : "Low", b.integration].filter(Boolean).map(esc).join(" · ")}</div></div></div>`).join("") + more(h.low_battery.length);
    if (!h.unavailable.length && !h.low_battery.length) lists = `<div class="li short"><span class="avatar-ic blue">${ic("ok")}</span><div class="txt"><div class="t1">All devices respond</div><div class="t2">No battery is at ${BATTERY_LOW}% or lower</div></div></div>`;
  }
  let note = "";
  if (isCustomer()) note = "";
  else if (old) note = "Update the HassFleet Connector on this home to 0.9.0 to see devices, batteries and memory use.";
  else if (h && !s && st.supervisor_version) note = "Update the HassFleet Connector app to 0.9.0 and restart it to see memory and processor use.";
  else if (h && !s) note = "Memory and processor use are only shown on Home Assistant OS and Supervised, through the connector app.";
  const foot = isCustomer() ? "" : `<div class="card-actions"><span class="muted">${note ? esc(note) : `Alert at ${DISK_FULL}% disk and ${BATTERY_LOW}% battery`}</span>${isAdmin() ? `<div class="right"><a class="btn plain" href="#/settings/notifications">Notifications</a></div>` : ""}</div>`;
  return `<section class="card"><h2>Health</h2>${body ? `<div class="kv">${body}</div>` : ""}${lists}${!body && !lists ? `<div class="empty">No data yet.</div>` : ""}${foot}</section>`;
}

// ---- log --------------------------------------------------------------------------

function logListHtml(logs) {
  const when = (l) => `${esc(ago(l.time))}${l.count > 1 ? ` · ${l.count}×` : ""}`;
  return `<div class="logs">${logs.map((l) => `
    <div class="log"><div class="lh"><span class="lvl ${/^warn/i.test(l.level) ? "w" : ""}">${esc(l.level)}</span><span class="lg">${esc(l.logger)}</span><span class="cnt">${when(l)}</span></div>
      <div class="msg">${esc(l.message)}</div>
      ${l.source ? `<div class="src">${esc(l.source)}</div>` : ""}
      ${l.exception ? `<details><summary>Traceback</summary><pre class="msg">${esc(l.exception)}</pre></details>` : ""}</div>`).join("")}</div>`;
}

function logCard(i) {
  const st = i.status;
  if (!st) return `<section class="card wide"><h2>Log</h2><div class="empty">No data yet.</div></section>`;
  const lg = st.log;
  const base = haURL(i);
  if (!lg) {
    const why = st.not_admin ? "Home Assistant only shows the log to an administrator." : i.mode !== "direct" ? "Update the HassFleet Connector on this home to 0.9.0 to see the log here." : "The log could not be read.";
    return `<section class="card wide"><h2>Log</h2><div class="empty">${esc(why)}</div></section>`;
  }
  const total = lg.errors + lg.warnings;
  const body = total ? `<div class="card-content"><div class="pills"><span class="pill ${lg.errors ? "e" : ""}">Errors ${lg.errors}</span><span class="pill ${lg.warnings ? "w" : ""}">Warnings ${lg.warnings}</span></div>${logListHtml(lg.recent)}</div>`
    : `<div class="li short"><span class="avatar-ic blue">${ic("ok")}</span><div class="txt"><div class="t1">No warnings or errors</div><div class="t2">Since Home Assistant last started</div></div></div>`;
  return `<section class="card wide"><h2>Log</h2>${body}
    <div class="card-actions"><span class="muted">Since Home Assistant last started</span><div class="right">
      ${total > lg.recent.length ? `<button class="btn plain" data-a="logs" data-id="${esc(i.id)}">Show all ${total}</button>` : ""}
      ${base ? `<a class="btn plain" href="${esc(base)}/config/logs" target="_blank" rel="noopener">${ic("open", "xs")}Logs in Home Assistant</a>` : ""}
    </div></div></section>`;
}

async function logDialog(i) {
  const d = openDialog(`Log of ${esc(i.name)}`, `<div class="empty">Loading…</div>`, `<button class="btn plain left" data-r="copy" disabled>${ic("copy", "xs")}Copy</button><button class="btn filled" data-r="0">Close</button>`);
  d.el.querySelector(".dialog").classList.add("wide-dialog");
  let logs = [];
  try {
    logs = await api("GET", `/api/instances/${i.id}/logs`);
    if (!$("#dialog")) return;
    d.body.innerHTML = logs.length ? logListHtml(logs) : `<p class="muted">No warnings or errors since Home Assistant last started.</p>`;
    d.actions.querySelector("[data-r=copy]").disabled = !logs.length;
  } catch (err) {
    d.body.innerHTML = `<p class="err-text">${esc(err.message)}</p>`;
  }
  d.el.addEventListener("click", (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r === "copy") {
      copyText(logs.map((l) => [`${l.level} ${new Date(l.time).toLocaleString()}${l.count > 1 ? ` (${l.count}×)` : ""} ${l.logger}${l.source ? ` (${l.source})` : ""}`, l.message, l.exception].filter(Boolean).join("\n")).join("\n\n"));
      return;
    }
    closeDialog();
  });
}

// ---- backups card -----------------------------------------------------------------

// copyCheck says whether a copy can be used, and when HassFleet last looked.
function copyCheck(c) {
  if (c.problem) return `<div class="t2 err-text">Damaged: ${esc(c.problem)}</div>`;
  if (!c.checked_at) return `<div class="t2">Not checked yet</div>`;
  return `<div class="t2 copy-ok">${ic("check", "xs")}Complete, checked ${esc(dayText(c.checked_at))}</div>`;
}

// copiesDropped is how many copies go when each instance keeps a number of
// them. Damaged copies do not count and the newest good automatic one is always
// kept, like in splitCopies in backup.go.
function copiesDropped(copies, keep) {
  let good = 0, bad = 0, drop = 0, auto = false;
  for (const c of copies) {
    const newestAuto = !auto && c.automatic && !c.problem;
    auto = auto || newestAuto;
    if (!newestAuto && (good >= keep || (c.problem && bad >= keep))) drop++;
    else if (c.problem) bad++;
    else good++;
  }
  return drop;
}

function backupsCard(i) {
  const st = i.status;
  if (!st) return kvCard("Backups", []);
  const b = st.backup;
  if (!b.available) return kvCard("Backups", [["Backups", "Not available on this installation"]]);
  const newest = (b.backups || [])[0];
  const rows = [
    ["Last backup", b.last_backup ? `<span class="${i.backup_overdue ? "err-text" : ""}">${esc(ago(b.last_backup))}${newest ? ` · ${newest.automatic ? "automatic" : "manual"}` : ""}</span>` : `<span class="err-text">None yet</span>`],
    ["In Home Assistant", `${b.count} backup${b.count === 1 ? "" : "s"}${newest && newest.size ? ` · newest ${sizeText(newest.size)}` : ""}`],
  ];
  if (b.busy && !i.backing_up && !i.not_running) rows.push(["Now", "Home Assistant is making a backup"]);
  if (b.last_failed) rows.push(["Last attempt", `<span class="err-text">Failed: ${esc(b.last_failed)}</span>`]);
  const copies = i.copies || [];
  let list = `<div class="sub">Copies in HassFleet (${copies.length})</div>`;
  if (i.copying) list += `<div class="li short"><span class="avatar-ic blue"><span class="spinner"></span></span><div class="txt"><div class="t1">Copying a backup…</div><div class="t2">This can take a while for a large backup</div></div></div>`;
  list += copies.map((c) => `<div class="li short"><span class="avatar-ic ${c.problem ? "red" : "blue"}">${ic(c.problem ? "alert" : "backup")}</span><div class="txt"><div class="t1">${esc(new Date(c.date).toLocaleString([], { dateStyle: "medium", timeStyle: "short" }))}</div>
      <div class="t2">${c.automatic ? "Automatic" : "Manual"} · ${sizeText(c.size)} · ${c.protected ? "encrypted" : `<span class="warn-text">not encrypted</span>`}</div>${copyCheck(c)}</div>
      ${can(i, "manage") ? `<a class="icon-btn" href="/api/instances/${encodeURIComponent(i.id)}/copies/${encodeURIComponent(c.id)}" download aria-label="Download this copy" title="Download">${ic("download")}</a>` : ""}</div>`).join("");
  if (!copies.length && !i.copying) list += `<div class="empty">${i.copy_backups ? "The next backup is copied here." : isCustomer() ? "None." : "None. HassFleet can keep copies of new backups, off the home."}</div>`;
  let toggle = "";
  if (can(i, "manage")) {
    toggle = `<div class="card-content"><div class="switch-row"><button class="switch" role="switch" aria-checked="${!!i.copy_backups}" aria-label="Copy every new backup to HassFleet" data-a="copy-toggle" data-id="${esc(i.id)}"></button><span>Copy every new backup to HassFleet</span></div>
      ${i.copy_backups && !i.copies_allowed ? `<p class="form-warn small" style="margin:8px 0 0">${esc(copiesHint(i))}</p>` : ""}</div>`;
  }
  return `<section class="card"><h2>Backups</h2><div class="kv">${rows.map(([k, v]) => `<div class="k">${k}</div><div>${v}</div>`).join("")}</div>${list}${toggle}
    <div class="card-actions"><span class="muted">${isAdmin() && S.settings && S.settings.keep_copies ? `HassFleet keeps ${keepText()}` : ""}</span><div class="right">
      ${can(i, "update") ? `<button class="btn filled" data-a="backup" data-id="${esc(i.id)}" ${canBackupNow(i) ? "" : "disabled"}>${ic("backup", "xs")}Back up now…</button>` : ""}
    </div></div></section>`;
}

// ---- opening Home Assistant through HassFleet ------------------------------------------

// openInfo says whether the caller may open a home through HassFleet now, and
// if not, why: the server's open_blocker, or worked out from open when the
// server does not say.
function openInfo(i) {
  if (i.can_open !== undefined) return { can: !!i.can_open, why: i.can_open ? "" : i.open_blocker || "not_allowed" };
  const o = i.open;
  const why = !o ? "not_allowed" : !o.domain ? "no_domain" : i.mode === "direct" ? "not_connector" : !i.online ? "offline" : !o.allowed ? "owner_off" : !o.on ? "switch_off" : "";
  return { can: !why, why };
}
const canOpenThrough = (i) => openInfo(i).can;

// before tells whether version a is older than b; unknown versions are not.
function before(a, b) {
  const p = (v) => /^\d+\.\d+\.\d+/.test(v || "") ? v.split(".").map((x) => parseInt(x, 10)) : null;
  const x = p(a), y = p(b);
  if (!x || !y) return false;
  for (let n = 0; n < 3; n++) if (x[n] !== y[n]) return x[n] < y[n];
  return false;
}

// openWhy is why a home cannot be opened through HassFleet, and for staff the
// step that fixes it. The step is HTML.
function openWhy(i) {
  const { can: ok, why } = openInfo(i);
  if (ok) return null;
  const name = esc(i.name), staff = !isCustomer();
  const w = (text, step) => ({ code: why, text, step: staff ? step : "Ask your IT team if you need it." });
  switch (why) {
    case "no_domain": return w("Opening through HassFleet is not set up yet.", isAdmin() ? `Follow the checklist under <a href="#/settings/connectors">Settings › Connectors</a>.` : "An admin has to set it up under Settings › Connectors.");
    case "not_connector": return w("This home is connected directly, so HassFleet cannot open it.", "Connect it with the HassFleet Connector to open it from here.");
    case "owner_off": return w("The connector there does not allow opening.", `${before(i.connector_version, "0.12.0") ? "Update the connector to 0.12.0 first. " : ""}${i.mode === "docker"
      ? `Start the connector on ${name} with <span class="mono">HASSFLEET_ALLOW_OPENING=true</span>.`
      : `Turn on <b>Allow opening from HassFleet</b> in the connector's configuration on ${name}, and restart the connector.`}`);
    case "switch_off": return w("Opening is switched off for this home.", can(i, "manage") ? "Switch it on on the home's page." : "Someone who manages it can switch it on on the home's page.");
    case "offline": return w(waiting(i) ? "It has not connected yet." : "It is offline.", "");
    default: return w("You may not open this home.", "Opening needs manage rights on this home.");
  }
}

// openButton is Open Home Assistant: through HassFleet when the caller may,
// else at the home's own address when one is known, else switched off with
// openWhy next to it.
function openButton(i, cls) {
  const label = `${ic("open", "s")}Open Home Assistant`;
  if (canOpenThrough(i)) return `<button class="btn ${cls}" data-a="open-through" data-id="${esc(i.id)}">${label}</button>`;
  const url = haURL(i);
  if (url) return `<a class="btn ${cls}" href="${esc(url)}" target="_blank" rel="noopener">${label}</a>`;
  return `<button class="btn ${cls}" disabled>${label}</button>`;
}

// openNote is the line under the button on a home's page.
function openNote(i) {
  const w = openWhy(i);
  if (canOpenThrough(i)) {
    const url = haURL(i);
    return url ? `Opens through HassFleet. Or use <a href="${esc(url)}" target="_blank" rel="noopener">its own address</a>.` : "";
  }
  const url = haURL(i);
  if (w.code === "switch_off" && can(i, "manage") && !isCustomer()) w.step = `<a href="#" data-a="jump" data-to="open">Switch it on below</a>.`;
  if (url) return can(i, "manage") && w.code !== "not_allowed" && w.code !== "not_connector" ? `Opens its own address, not through HassFleet. ${w.text} ${w.step}` : "";
  const set = can(i, "manage") && !isCustomer() ? ` <a href="#" data-a="address" data-id="${esc(i.id)}">Set its own address</a> to open it directly.` : "";
  return `${w.text} ${w.step}${set}`;
}

async function openThrough(i) {
  // The window opens right at the click, or the browser blocks it.
  const w = window.open("", "_blank");
  if (w) w.opener = null;
  try {
    const { url } = await api("POST", `/api/instances/${encodeURIComponent(i.id)}/open`);
    if (w) w.location.replace(url);
    else openDialog(`Open ${esc(i.name)}`, `<p style="margin:0">Your browser blocked the new window. This link works once, for a minute.</p>`, `<a class="btn filled" href="${esc(url)}" target="_blank" rel="noopener noreferrer">${ic("open", "xs")}Open Home Assistant</a>`);
    setTimeout(() => refreshAll(true), 3000);
  } catch (err) { if (w) w.close(); toast(err.message); refreshAll(true); }
}

function openCard(i) {
  const o = i.open, name = esc(i.name);
  if (!o) return "";
  const card = (body, foot) => `<section class="card"><h2>Open through HassFleet</h2>${body}${foot || ""}</section>`;
  const why = (icon, title, text) => `<div class="li short" style="align-items:flex-start"><span class="avatar-ic">${ic(icon)}</span><div class="txt"><div class="t1">${title}</div><div class="t2">${text}</div></div></div>`;
  if (!o.domain) return card(why("lan", "No domain yet", isAdmin() ? `Set the domain for homes under <a href="#/settings/connectors">Settings › Connectors</a> first. A checklist there shows what else it needs.` : "An admin has to set the domain for homes first, under Settings › Connectors."));
  if (i.mode === "direct") return card(why("lan", "Needs the connector", `${name} is connected directly. HassFleet opens homes over the connector only.`));
  if (!i.online && !o.on) return card(why("offline", waiting(i) ? `${name} has not connected yet` : `${name} is offline`, `HassFleet knows whether opening is allowed when the connector ${waiting(i) ? "connects" : "is back"}.`));
  if (i.online && !o.allowed) {
    const how = i.mode === "docker" ? `Start the connector on ${name} with <span class="mono">HASSFLEET_ALLOW_OPENING=true</span>.` : `Turn on <b>Allow opening from HassFleet</b> in the connector's configuration on ${name}, and restart the connector.`;
    return card(why("lan", "Not allowed on this home", `${before(i.connector_version, "0.12.0") ? "Update the connector to 0.12.0 first. " : ""}${how} HassFleet cannot turn it on itself.`));
  }
  const g = S.groups.find((x) => x.id === i.group);
  const theirs = g && g.allow_open ? `, and ${esc(g.name)}'s people` : "";
  const sw = `<div class="card-content"><div class="switch-row"><button class="switch" role="switch" aria-checked="${o.on}" aria-label="Open ${name} through HassFleet" data-a="open-toggle" data-id="${esc(i.id)}"></button><span>Open ${name} through HassFleet</span></div>
    ${o.on ? "" : `<p class="muted" style="margin:12px 0 0">People who may manage ${name}${theirs} can then open its Home Assistant from here, also from outside. They still sign in to Home Assistant itself.</p>`}</div>`;
  if (!o.on) return card(sw);
  const at = (t) => { const d = new Date(t), hm = d.toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" }); return d.toDateString() === new Date().toDateString() ? hm : `${dayShort(d)}, ${hm}`; };
  const rows = [
    ["Allowed by", o.allowed ? `The connector on ${name}${o.since ? ` <span class="muted">· on since ${dayShort(new Date(o.since))}</span>` : ""}` : `<span class="muted">Not known while ${name} is offline</span>`],
    ["Address", `<span class="mono">${esc(String(o.address || "").replace(/^https?:\/\//, ""))}</span>`],
    ["Who", `People who may manage ${name}${theirs}`],
    ["Open now", (o.now || []).length ? o.now.map((n) => `<div>${n.name === S.me.user.username ? "You" : esc(n.name)} · since ${at(n.since)}</div>`).join("") : "Nobody"],
  ];
  return card(sw + `<div class="kv">${rows.map(([k, v]) => `<div class="k">${k}</div><div>${v}</div>`).join("")}</div>`,
    `<div class="card-actions"><span class="muted">You still sign in to Home Assistant itself</span><div class="right">${(o.now || []).length ? `<button class="btn plain" data-a="open-close" data-id="${esc(i.id)}">Close all</button>` : ""}<button class="btn filled" data-a="open-through" data-id="${esc(i.id)}" ${canOpenThrough(i) ? "" : "disabled"}>${ic("open", "xs")}Open</button></div></div>`);
}

function openHA(i) { const u = haURL(i); if (u) window.open(u, "_blank", "noopener"); }

// loadRouteData fetches what the current page shows beyond the instances.
async function loadRouteData() {
  const r = route();
  if (r === "settings") await loadSettings();
  if (r === "settings" && S.settingsTab === "people") await loadUsers();
  if (r === "settings" && S.settingsTab === "notifications") await loadNotify();
  if (r === "settings" && S.settingsTab === "sso") await loadSSO();
  if (r === "customer" && isAdmin()) [S.notify] = await Promise.all([api("GET", "/api/notify").catch(() => null), loadUsers()]);
  if (wantsEvents()) S.events = await api("GET", "/api/events").catch(() => []);
  if (r === "instance" && S.instances.some((i) => i.id === S.detailId)) await loadHistory(S.detailId);
  if (r === "instance" && isAdmin() && !S.settings) S.settings = await api("GET", "/api/settings").catch(() => null);
}
// wantsEvents: the page shows what happened.
function wantsEvents() {
  const r = route();
  return r === "activity" || r === "instance" || r === "customer" || (r === "fleet" && isCustomer());
}

async function loadMe() { S.me = await api("GET", "/api/state"); }
async function loadInstances(poll = false) {
  [S.instances, S.groups] = await Promise.all([api("GET", "/api/instances", undefined, poll), api("GET", "/api/groups", undefined, poll)]);
}

// ---- top level render -----------------------------------------------------

function render() {
  const me = S.me;
  if (!me) return;
  closeMenu();
  if (!me.has_admin) return renderSetup(1);
  if (me.auth_state === "enroll") return renderEnroll(!me.setup_done);
  if (me.auth_state === "mfa") return renderMFA();
  if (route() === "invite") return renderInvite(S.inviteToken);
  if (!me.logged_in) { const error = S.loginError || ""; S.loginError = ""; return renderLogin(error); }
  if (!me.setup_done) return renderSetup(Math.min((me.setup_step || 1) + 2, 4));
  renderShell();
}

// ---- login ----------------------------------------------------------------

function passkeysAvailable() {
  return !!(window.PublicKeyCredential && window.isSecureContext && !/^[\d.]+$|:/.test(location.hostname));
}

function onboardCard(id, body, actions) {
  return `<div class="onboard"><form class="card" id="${id}" autocomplete="on">
    <div class="brandbar"><img src="icon.svg" alt="">HassFleet</div>
    <div class="card-content">${body}</div>
    <div class="card-actions">${actions}</div>
  </form></div>`;
}

async function afterSignIn() {
  await loadMe();
  if (S.me.logged_in && S.me.setup_done) {
    await loadInstances();
    await loadRouteData();
  }
  render();
  if (S.me.logged_in && S.me.setup_done) showWhatsNew();
}

async function signOutPending() {
  await api("POST", "/api/logout").catch(() => {});
  await loadMe();
  render();
}

function renderLogin(error = "") {
  const was = $("#lu") ? $("#lu").value : "";
  const sso = S.me.sso && S.me.sso.enabled;
  app().innerHTML = onboardCard("login-form", `
      <p class="muted" style="margin-top:0">Log in to see your homes.</p>
      ${error ? `<p class="form-error" role="alert">${esc(error)}</p>` : ""}
      ${sso ? `<div class="sso-first"><a class="btn filled block" href="/api/sso/start?purpose=login">${ic("key", "s")}Sign in with ${esc(ssoLabel())}</a><div class="or">or with a HassFleet account</div></div>` : ""}
      <div class="field"><label for="lu">Username</label><input id="lu" autocomplete="username" value="${esc(was)}" required></div>
      <div class="field"><label for="lp">Password</label><input id="lp" type="password" autocomplete="current-password" required></div>`,
    `${passkeysAvailable() ? `<button class="btn plain" type="button" id="pk-login">${ic("key", "xs")}Sign in with a passkey</button>` : "<span></span>"}
     <div class="right"><button class="btn ${sso ? "outlined" : "filled"}" type="submit">Log in</button></div>`);
  if (was) $("#lp").focus();
  else if (!sso) $("#lu").focus();
  $("#login-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    try {
      await api("POST", "/api/login", { username: $("#lu").value.trim(), password: $("#lp").value });
      await afterSignIn();
    } catch (err) { renderLogin(err.message); }
  });
  const pk = $("#pk-login");
  if (pk) pk.onclick = async () => {
    try {
      const begin = await api("POST", "/api/login/passkey/begin");
      const cred = await navigator.credentials.get({ publicKey: requestOptions(begin.options.publicKey) });
      await api("POST", `/api/login/passkey/finish?token=${encodeURIComponent(begin.token)}`, assertionJSON(cred));
      await afterSignIn();
    } catch (err) { if (err.name !== "NotAllowedError") renderLogin(err.message); }
  };
}

function renderMFA(error = "", recovery = false) {
  app().innerHTML = onboardCard("mfa-form", `
      <h2 style="margin:0 0 8px;font-size:24px;font-weight:400">Two-factor sign-in</h2>
      <p class="muted" style="margin-top:0">${recovery ? "Enter one of your recovery codes. Each code works once." : "Open your authenticator app and enter the 6-digit code for HassFleet."}</p>
      ${error ? `<p class="form-error">${esc(error)}</p>` : ""}
      <div class="field"><label for="mc">${recovery ? "Recovery code" : "Code"}</label>
        <input id="mc" ${recovery ? `autocomplete="off" placeholder="xxxx-xxxx"` : `inputmode="numeric" autocomplete="one-time-code" maxlength="6" placeholder="123456"`} spellcheck="false" required></div>`,
    `<button class="btn plain" type="button" id="mfa-switch">${recovery ? "Use the authenticator app" : "Use a recovery code"}</button>
     <div class="right"><button class="btn plain" type="button" id="mfa-cancel">Cancel</button><button class="btn filled" type="submit">Verify</button></div>`);
  $("#mc").focus();
  $("#mfa-switch").onclick = () => renderMFA("", !recovery);
  $("#mfa-cancel").onclick = signOutPending;
  $("#mfa-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    try {
      const r = await api("POST", "/api/login/mfa", { code: $("#mc").value.trim() });
      if (r.recovery_left !== undefined) toast(`Recovery code used. ${r.recovery_left} left${r.recovery_left < 3 ? "; make new ones in Settings" : ""}.`);
      await afterSignIn();
    } catch (err) {
      await loadMe().catch(() => {});
      if (S.me.auth_state !== "mfa") return renderLogin("Too many wrong codes. Log in again.");
      renderMFA(err.message, recovery);
    }
  });
}

// Sets up the authenticator app: during first-run setup, or at the first
// login after upgrading from a version without two-factor sign-in.
async function renderEnroll(inSetup) {
  let t;
  try { t = await api("POST", "/api/2fa/begin", {}); }
  catch (_) { await loadMe().catch(() => {}); return render(); }
  const body = `
    <p class="muted" style="margin-top:0">HassFleet can update every Home Assistant you manage, so a password alone is not enough. Use an authenticator app such as Google Authenticator, Microsoft Authenticator, 1Password, Bitwarden or Aegis.</p>
    <ol class="steps">
      <li><div>Scan this QR code with the app.
        <div class="qr"><img src="${esc(t.qr)}" alt="QR code for the authenticator app" width="180" height="180"></div>
        <div class="muted" style="font-size:14px">Can't scan? Enter this key: <span class="mono" id="tsecret">${esc(t.secret.replace(/(.{4})/g, "$1 ").trim())}</span>
          <button class="icon-btn sm" type="button" data-copy-secret aria-label="Copy key">${ic("copy", "s")}</button></div></div></li>
      <li><div>Enter the 6-digit code the app shows.
        <div class="field" style="margin-top:8px"><label for="ec">Code</label><input id="ec" inputmode="numeric" autocomplete="one-time-code" maxlength="6" placeholder="123456" required></div>
        <p class="form-error" id="ec-err" hidden></p></div></li>
    </ol>`;
  const title = "Secure your account";
  if (inSetup) {
    app().innerHTML = setupFrame(2, title, `<form id="enroll-form">${body}</form>`,
      `<span class="muted">Step 2 of 5</span><div class="right"><button class="btn filled" type="submit" form="enroll-form">Verify</button></div>`);
  } else {
    app().innerHTML = onboardCard("enroll-form", `<h2 style="margin:0 0 8px;font-size:24px;font-weight:400">${title}</h2>${body}`,
      `<button class="btn plain" type="button" id="en-cancel">Log out</button><div class="right"><button class="btn filled" type="submit">Verify</button></div>`);
    $("#en-cancel").onclick = signOutPending;
  }
  $("#ec").focus();
  $("[data-copy-secret]").onclick = () => copyText(t.secret, $("#tsecret"));
  $("#enroll-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    try {
      const r = await api("POST", "/api/2fa/confirm", { code: $("#ec").value.trim() });
      showRecoveryCodes(r.recovery_codes, inSetup);
    } catch (err) {
      const box = $("#ec-err");
      box.textContent = err.message; box.hidden = false;
    }
  });
}

function recoveryBlock(codes) {
  return `<div class="recovery mono" id="rcodes">${codes.map((c) => `<span>${esc(c)}</span>`).join("")}</div>
    <div style="display:flex;gap:8px;flex-wrap:wrap;margin-top:8px">
      <button class="btn outlined" type="button" data-rc="copy">${ic("copy", "xs")}Copy</button>
      <button class="btn outlined" type="button" data-rc="download">${ic("download", "xs")}Download</button>
    </div>`;
}

function wireRecovery(root, codes) {
  root.querySelector("[data-rc=copy]").onclick = () => copyText(codes.join("\n"), root.querySelector("#rcodes"));
  root.querySelector("[data-rc=download]").onclick = () => {
    const blob = new Blob([`HassFleet recovery codes (${location.host})\nEach code works once.\n\n${codes.join("\n")}\n`], { type: "text/plain" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob); a.download = "hassfleet-recovery-codes.txt"; a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  };
}

function showRecoveryCodes(codes, inSetup) {
  const body = `
    <p class="muted" style="margin-top:0">If you lose your phone, these codes let you sign in. Each works once. Store them somewhere safe, such as your password manager.</p>
    ${recoveryBlock(codes)}
    <label class="check" style="margin-top:16px"><input type="checkbox" id="rc-ok"> I have saved these codes</label>`;
  const actions = `${inSetup ? `<span class="muted">Step 2 of 5</span>` : "<span></span>"}<div class="right"><button class="btn filled" type="button" id="rc-next" disabled>Continue</button></div>`;
  app().innerHTML = inSetup ? setupFrame(2, "Save your recovery codes", body, actions)
    : onboardCard("rc-form", `<h2 style="margin:0 0 8px;font-size:24px;font-weight:400">Save your recovery codes</h2>${body}`, actions);
  wireRecovery(app(), codes);
  $("#rc-ok").onchange = (e) => { $("#rc-next").disabled = !e.target.checked; };
  $("#rc-next").onclick = () => afterSignIn();
}

// ---- guided setup -----------------------------------------------------------

function setupFrame(step, title, body, actions) {
  return `
  <div class="onboard"><div class="card">
    <div class="brandbar"><img src="icon.svg" alt="">HassFleet</div>
    <div class="card-content">
      <div class="stepper" aria-label="Step ${step} of 5">${[1, 2, 3, 4, 5].map((n) => `<span class="${n <= step ? "on" : ""}"></span>`).join("")}</div>
      <h2 style="margin:0 0 8px;font-size:24px;font-weight:400">${title}</h2>
      ${body}
    </div>
    <div class="card-actions">${actions}</div>
  </div></div>`;
}

function renderSetup(step, error = "") {
  if (step === 1) {
    app().innerHTML = setupFrame(1, "Welcome to HassFleet",
      `<p class="muted">HassFleet shows every Home Assistant you look after on one screen: updates, Repairs and backups, with an Update button. This takes about two minutes.</p>
       <p style="margin:16px 0 12px;font-weight:500">First, create the admin account for this dashboard.</p>
       <p class="form-error" id="s-err" role="alert" hidden></p>
       <div class="field"><label for="sc">Setup code</label><input id="sc" autocomplete="off" spellcheck="false" placeholder="XXXX-XXXX-XXXX" style="text-transform:uppercase">
         <span class="hint">Shown in the HassFleet log: the app's <b>Log</b> tab in Home Assistant, or <span class="mono">docker logs hassfleet</span>. It proves you run this server.</span></div>
       <div class="field"><label for="su">Username</label><input id="su" autocomplete="username"></div>
       <div class="field"><label for="sp">Password</label><input id="sp" type="password" autocomplete="new-password"><span class="hint">At least 10 characters.</span></div>
       <div class="field"><label for="sp2">Repeat password</label><input id="sp2" type="password" autocomplete="new-password"></div>`,
      `<span class="muted">Step 1 of 5</span><div class="right"><button class="btn plain" id="s-restore">Restore a backup</button><button class="btn filled" id="s-next">Create account</button></div>`);
    $("#sc").focus();
    $("#s-restore").onclick = () => renderRestore($("#sc").value.trim());
    const fail = (msg) => { const box = $("#s-err"); box.textContent = msg; box.hidden = false; box.scrollIntoView({ block: "nearest" }); };
    $("#s-next").onclick = async () => {
      const c = $("#sc").value.trim(), u = $("#su").value.trim(), p = $("#sp").value, p2 = $("#sp2").value;
      if (p !== p2) return fail("The passwords do not match.");
      try {
        await api("POST", "/api/setup/admin", { setup_code: c, username: u, password: p });
        await loadMe();
        render();
      } catch (err) { fail(err.message); }
    };
    ["#sc", "#su", "#sp", "#sp2"].forEach((id) => { $(id).onkeydown = (e) => { if (e.key === "Enter") $("#s-next").click(); }; });
    return;
  }

  if (step === 3) {
    const port = S.me.control_port || "7443";
    // Opened over HTTPS: connectors can come the same way.
    const suggested = S.me.public_address || (location.protocol === "https:" ? `https://${location.host}` : `${location.hostname}:${port}`);
    app().innerHTML = setupFrame(3, "Where can connectors reach HassFleet?",
      `<p class="muted">Each Home Assistant runs a small connector that connects <b>out</b> to HassFleet, so your homes need no port forwarding. Only HassFleet must be reachable.</p>
       <ul class="muted" style="padding-left:20px">
         <li>Through your web proxy (HTTPS): enter <span class="mono">https://</span> and the dashboard's name. No other port is needed. Tell HassFleet the proxy's address too (HASSFLEET_TRUSTED_PROXIES).</li>
         <li>All homes on this network: use this machine's IP or name.</li>
         <li>Without a proxy, homes elsewhere: use a public name (or Tailscale name) and forward TCP ${esc(port)} to this machine.</li>
       </ul>
       ${error ? `<p class="form-error">${esc(error)}</p>` : ""}
       <div class="field"><label for="sa">Domain or IP address for connectors</label><input id="sa" value="${esc(suggested)}" placeholder="https://hassfleet.example.com or 192.168.1.20" spellcheck="false"><span class="hint">Without https://, port ${esc(port)} is added when you leave it out. You can also change this on the next step or in Settings.</span></div>
       <p class="form-warn" id="sa-warn" ${isLoopback(suggested) ? "" : "hidden"}>"localhost" only works for a connector on this same machine. Use this machine's IP address or a domain name.</p>
       <p class="muted" style="font-size:14px">Certificate fingerprint (connectors check this): <span class="mono">${esc(S.me.fingerprint || "")}</span></p>`,
      `<span class="muted">Step 3 of 5</span><div class="right"><button class="btn filled" id="s-next">Next</button></div>`);
    $("#sa").oninput = () => { $("#sa-warn").hidden = !isLoopback($("#sa").value); };
    $("#sa").select();
    $("#s-next").onclick = async () => {
      try {
        await api("POST", "/api/setup/address", { public_address: $("#sa").value });
        await loadMe();
        renderSetup(4);
      } catch (err) { renderSetup(3, err.message); }
    };
    return;
  }

  if (step === 4) {
    app().innerHTML = setupFrame(4, "Add your first home", `<div id="wiz"></div>`,
      `<span class="muted">Step 4 of 5</span><div class="right" id="wiz-actions"></div>`);
    startWizard({
      mount: $("#wiz"), actions: $("#wiz-actions"), inSetup: true,
      onDone: () => renderSetup(5),
      onSkip: () => renderSetup(5, "", true),
    });
    return;
  }

  // step 5
  const skipped = arguments[2] === true;
  app().innerHTML = setupFrame(5, "You're all set",
    `<p class="muted">${skipped ? "You can add homes any time with <b>Add a home</b> on the Overview." : "HassFleet checks your homes every two minutes. Updates and Repairs show up on the Overview."}</p>
     <p class="muted">Tip: open HassFleet through your reverse proxy (for example Zoraxy) with HTTPS when you use it outside your home.</p>`,
    `<span class="muted">Step 5 of 5</span><div class="right"><button class="btn filled" id="s-next">Open dashboard</button></div>`);
  $("#s-next").onclick = async () => {
    await api("POST", "/api/setup/finish");
    await loadMe();
    await loadInstances();
    location.hash = "#/fleet";
    render();
  };
}

// renderRestore replaces the setup with a backup of another HassFleet.
function renderRestore(code = "") {
  app().innerHTML = `
  <div class="onboard"><form class="card" id="rs-form">
    <div class="brandbar"><img src="icon.svg" alt="">HassFleet</div>
    <div class="card-content">
      <h2 style="margin:0 0 8px;font-size:24px;font-weight:400">Restore a backup</h2>
      <p class="muted">This HassFleet takes over from the one the backup was made of: its homes, people, settings and keys. Switch the old one off first.</p>
      <p class="form-error" id="rs-err" hidden></p>
      <div class="field"><label for="rc">Setup code</label><input id="rc" autocomplete="off" spellcheck="false" placeholder="XXXX-XXXX-XXXX" style="text-transform:uppercase" value="${esc(code)}" required>
        <span class="hint">Shown in the HassFleet log: the app's <b>Log</b> tab in Home Assistant, or <span class="mono">docker logs hassfleet</span>.</span></div>
      <div class="field"><label for="rf">Backup file</label><input id="rf" type="file" accept=".hfbackup" required><span class="hint">Downloaded under Settings › Backups; its name ends in <span class="mono">.hfbackup</span>.</span></div>
      <div class="field"><label for="rp">Password of the backup</label><input id="rp" type="password" autocomplete="off" required></div>
    </div>
    <div class="card-actions"><button class="btn plain" type="button" id="rs-back">Back</button><div class="right"><button class="btn filled" type="submit" id="rs-ok">Restore</button></div></div>
  </form></div>`;
  $(code ? "#rf" : "#rc").focus();
  $("#rs-back").onclick = () => renderSetup(1);
  $("#rs-form").onsubmit = async (e) => {
    e.preventDefault();
    const btn = $("#rs-ok"), error = $("#rs-err");
    btn.disabled = true;
    error.hidden = true;
    try {
      const res = await fetch("/api/setup/restore", {
        method: "POST", credentials: "same-origin",
        headers: { "X-HassFleet": "1", "X-Setup-Code": $("#rc").value.trim(), "Content-Type": "application/json" },
        body: JSON.stringify({ password: $("#rp").value, file: await fileBase64($("#rf").files[0]) }),
      });
      const out = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(sentence(out.error || `Request failed (${res.status})`));
      renderRestored(out);
    } catch (err) {
      error.textContent = err.message;
      error.hidden = false;
      btn.disabled = false;
    }
  };
}

function fileBase64(file) {
  return new Promise((resolve, reject) => {
    const r = new FileReader();
    r.onload = () => resolve(r.result.slice(r.result.indexOf(",") + 1));
    r.onerror = () => reject(new Error("The file could not be read."));
    r.readAsDataURL(file);
  });
}

function renderRestored(out) {
  const n = (count, one, many) => `${count} ${count === 1 ? one : many}`;
  app().innerHTML = `
  <div class="onboard"><div class="card">
    <div class="brandbar"><img src="icon.svg" alt="">HassFleet</div>
    <div class="card-content">
      <h2 style="margin:0 0 8px;font-size:24px;font-weight:400">Restored</h2>
      <p class="muted">${n(out.instances, "home", "homes")}, ${n(out.people, "account", "accounts")} and your settings are back, as they were on ${esc(new Date(out.created).toLocaleString([], { dateStyle: "medium", timeStyle: "short" }))}. Log in with your own account from before.</p>
      ${out.connectors ? `<p class="muted">${out.connectors === 1 ? "The connector connects by itself" : "The connectors connect by themselves"} when <span class="mono">${esc(out.public_address)}</span> leads to this machine. If the address changed, point its name or port forwarding here.</p>` : ""}
    </div>
    <div class="card-actions"><div class="right"><button class="btn filled" id="rs-login">Log in</button></div></div>
  </div></div>`;
  $("#rs-login").onclick = async () => { await loadMe(); render(); };
}

// ---- add instance wizard (always guided) --------------------------------------

let wizardTimer = null;
function stopWizardTimer() { if (wizardTimer) { clearInterval(wizardTimer); wizardTimer = null; } }

/**
 * Renders the guided "add instance" flow into opts.mount, with its buttons in
 * opts.actions. Used both inside setup and inside a dialog.
 * opts.reconnect = instance: skip naming and issue a new connection key.
 */
function startWizard(opts) {
  const W = { step: "type", name: "", mode: "app", id: null, key: "", error: "", startedAt: Date.now(), inst: null,
    group: opts.group || (isAdmin() ? "" : ((S.groups.find((g) => g.access === "manage") || {}).id || "")) };
  stopWizardTimer();

  const set = (html, actions) => { opts.mount.innerHTML = html; opts.actions.innerHTML = actions; };

  async function cancel() {
    stopWizardTimer();
    // A key that was never used is cleaned up so it cannot be used later.
    if (W.id && !opts.reconnect) {
      const inst = await api("GET", `/api/instances/${W.id}`).catch(() => null);
      if (inst && !inst.enrolled) await api("DELETE", `/api/instances/${W.id}`).catch(() => {});
    }
    opts.onCancel && opts.onCancel();
  }

  function typeStep() {
    const choice = (v, title, tag, text, icon) => `
      <label class="choice"><input type="radio" name="mode" value="${v}" ${W.mode === v ? "checked" : ""}>
        <div><div class="t1">${title}${tag ? `<span class="tag">${tag}</span>` : ""}</div><div class="t2">${text}</div></div></label>`;
    set(`
      ${W.error ? `<p class="form-error">${esc(W.error)}</p>` : ""}
      <div class="field"><label for="wn">Name</label><input id="wn" maxlength="60" placeholder="e.g. Home, Parents, Holiday house" value="${esc(W.name)}"></div>
      ${!opts.reconnect && (S.groups.length || !isAdmin()) ? `<div class="field"><label for="wg">Customer</label><select id="wg" class="select">
        ${isAdmin() ? `<option value="">No customer</option>` : ""}${S.groups.filter((g) => isAdmin() || g.access === "manage").map((g) => `<option value="${esc(g.id)}" ${W.group === g.id ? "selected" : ""}>${esc(g.name)}</option>`).join("")}</select></div>` : ""}
      <p style="margin:0 0 8px;font-weight:700">How does HassFleet reach this home?</p>
      <div class="choices">
        ${choice("app", "Home Assistant app", "Recommended", "For Home Assistant OS and Supervised. Install the HassFleet Connector app; no token needed, no port forwarding.")}
        ${choice("docker", "Docker container", "", "For Home Assistant Container. Run the connector next to it with a long-lived access token.")}
        ${choice("direct", "Direct connection", "", "No connector. HassFleet connects to a URL you give (local or Nabu Casa) with a long-lived token. The URL must be reachable from here.")}
      </div>`,
      `${opts.inSetup ? `<button class="btn plain" data-w="skip">Skip for now</button>` : `<button class="btn plain" data-w="cancel">Cancel</button>`}
       <button class="btn filled" data-w="next">Next</button>`);
    $("#wn", opts.mount).focus();
  }

  function waitingRow() {
    if (W.inst && W.inst.online && W.inst.status) {
      return `<div class="waiting ok">${ic("ok")}<div><b>${esc(W.name)} is connected.</b> <span class="muted">Home Assistant ${esc(W.inst.status.version)}</span></div></div>`;
    }
    if (W.inst && W.inst.online) {
      return `<div class="waiting"><div class="spinner"></div><div>Connected. Reading the first status…</div></div>`;
    }
    return `<div class="waiting"><div class="spinner"></div><div>Waiting for <b>${esc(W.name)}</b> to connect… <span class="muted">This updates by itself.</span></div></div>`;
  }

  function addressRow() {
    const addr = (S.me && S.me.public_address) || "";
    if (W.editAddr) {
      return `<div class="addr-row editing">
        <div class="field" style="flex:1;margin:0"><label for="wa">Domain or IP address for connectors</label><input id="wa" value="${esc(addr)}" placeholder="https://hassfleet.example.com" spellcheck="false">
        <span class="hint">https:// goes through your web proxy. Without it, homes elsewhere need TCP ${esc((S.me && S.me.control_port) || "7443")} forwarded to this machine. Saving makes a new key.</span></div>
        <div class="addr-btns"><button class="btn plain" data-w="addr-cancel">Cancel</button><button class="btn filled" data-w="addr-save">Save</button></div>
      </div>${W.addrError ? `<p class="form-error">${esc(W.addrError)}</p>` : ""}`;
    }
    return `<div class="addr-row"><div style="flex:1">The connector connects to <span class="mono"><b>${esc(addr)}</b></span>
      ${isLoopback(addr) ? `<div class="form-warn" style="margin:4px 0 0">"localhost" only works for a connector on this same machine.</div>` : ""}</div>
      <button class="btn plain" data-w="addr-edit">Change</button></div>`;
  }

  function connectStep() {
    const keyBox = `<div class="copybox"><span class="mono" id="wkey">${esc(W.key)}</span><button class="icon-btn sm" data-w="copy" aria-label="Copy connection key">${ic("copy", "s")}</button></div>`;
    let steps;
    if (W.mode === "app") {
      steps = `
      <ol class="steps">
        <li><div>Add the HassFleet app repository to that Home Assistant.
          <div style="margin-top:8px;display:flex;flex-wrap:wrap;gap:8px"><a class="btn outlined" href="${ADD_REPO_LINK}" target="_blank" rel="noopener">${ic("open", "xs")}Add to my Home Assistant</a></div>
          <div class="muted" style="margin-top:6px;font-size:14px">Or by hand: Settings › Apps › Install app › ⋮ › Repositories, add <span class="mono">${esc(REPO_URL)}</span></div></div></li>
        <li><div>Install <b>HassFleet Connector</b> from the app store.</div></li>
        <li><div>Open the app's <b>Configuration</b> tab, paste this connection key, save, and start the app.${keyBox}
          <div class="muted" style="margin-top:6px;font-size:14px">The key works once and expires in 7 days.</div></div></li>
      </ol>`;
    } else {
      const compose = `services:
  hassfleet-connector:
    image: ghcr.io/thetractorhacker/hassfleet-connector:latest
    restart: unless-stopped
    environment:
      HASSFLEET_KEY: "${W.key}"
      HA_URL: "http://192.168.1.10:8123"
      HA_TOKEN: "paste-your-long-lived-token"
    volumes:
      - ./hassfleet-connector:/data`;
      steps = `
      <ol class="steps">
        <li><div>In that Home Assistant, open your profile › <b>Security</b> › <b>Long-lived access tokens</b> and create a token (the user must be an administrator).</div></li>
        <li><div>Add this service to a Compose file on the same machine, fill in <b>HA_URL</b> and <b>HA_TOKEN</b>, and run <span class="mono">docker compose up -d</span>.
          <div class="copybox"><span class="mono" id="wcompose">${esc(compose)}</span><button class="icon-btn sm" data-w="copy-compose" aria-label="Copy Compose file">${ic("copy", "s")}</button></div></div></li>
      </ol>`;
    }
    const done = W.inst && W.inst.online && W.inst.status;
    set(`${opts.reconnect ? `<p class="muted" style="margin-top:0">A new key for <b>${esc(W.name)}</b>. The current connection keeps working until the connector uses this key.</p>` : ""}
      ${addressRow()}${steps}<div id="wwait">${waitingRow()}</div>`,
      `<button class="btn plain" data-w="cancel">${opts.inSetup ? "Back" : "Cancel"}</button>
       <button class="btn filled" data-w="finish" ${done ? "" : "disabled"}>Continue</button>`);
  }

  function directStep() {
    set(`
      ${W.error ? `<p class="form-error">${esc(W.error)}</p>` : ""}
      <ol class="steps">
        <li><div>In that Home Assistant, open your profile › <b>Security</b> › <b>Long-lived access tokens</b> and create a token. Use an administrator account, otherwise Repairs stay empty.</div></li>
        <li><div>Enter the address HassFleet can reach and paste the token.</div></li>
      </ol>
      <div class="field"><label for="wu">Home Assistant URL</label><input id="wu" placeholder="http://192.168.1.10:8123 or https://….ui.nabu.casa" value="${esc(W.url || "")}"></div>
      <div class="field"><label for="wt">Long-lived access token</label><textarea id="wt" spellcheck="false"></textarea><span class="hint">Stored encrypted. You can revoke it in Home Assistant at any time.</span></div>
      <div id="wwait"></div>`,
      `<button class="btn plain" data-w="back">Back</button><button class="btn filled" data-w="connect">Connect</button>`);
    $("#wu", opts.mount).focus();
  }

  function doneStep() {
    stopWizardTimer();
    const st = W.inst.status || {};
    const ups = (st.updates || []).length, reps = (st.issues || []).length;
    set(`
      <div class="waiting ok">${ic("ok")}<div><b>${esc(W.name)} is connected.</b></div></div>
      <div class="summary">
        <div><span>Version</span>${esc(st.version || "–")}</div>
        <div><span>Installation</span>${esc(st.install_type || "–")}</div>
        <div><span>Updates</span>${ups ? `${ups} available` : "Up to date"}</div>
        <div><span>Repairs</span>${reps || "None"}</div>
      </div>`,
      `<span></span><button class="btn filled" data-w="close">${opts.inSetup ? "Next" : "Finish"}</button>`);
  }

  function poll() {
    stopWizardTimer();
    const tick = async () => {
      try {
        const inst = await api("GET", `/api/instances/${W.id}`, undefined, true);
        // For a new key on an existing instance, wait for a fresh connection.
        if (opts.reconnect && inst.since && new Date(inst.since).getTime() < W.startedAt) inst.online = false;
        W.inst = inst;
        const box = $("#wwait", opts.mount);
        if (box) box.innerHTML = waitingRow();
        const fin = $("[data-w=finish]", opts.actions);
        if (fin) fin.disabled = !(inst.online && inst.status);
        if (W.mode === "direct" && (inst.status || inst.last_error)) {
          if (inst.status) doneStep();
          else if (box) box.innerHTML = `<p class="form-error">${esc(inst.last_error)}</p>`;
        }
      } catch (_) { /* keep waiting */ }
    };
    tick();
    wizardTimer = setInterval(tick, 2000);
  }

  async function onAction(a) {
    if (a === "cancel") return W.step === "connect" && opts.inSetup && !opts.reconnect ? (await cancelToType()) : cancel();
    if (a === "skip") { stopWizardTimer(); return opts.onSkip && opts.onSkip(); }
    if (a === "copy") return copyText(W.key, $("#wkey", opts.mount));
    if (a === "copy-compose") return copyText($("#wcompose", opts.mount).textContent, $("#wcompose", opts.mount));
    if (a === "addr-edit") { W.editAddr = true; W.addrError = ""; connectStep(); const i = $("#wa", opts.mount); i.focus(); i.select(); return; }
    if (a === "addr-cancel") { W.editAddr = false; W.addrError = ""; return connectStep(); }
    if (a === "addr-save") {
      const value = $("#wa", opts.mount).value;
      try {
        await api("POST", "/api/setup/address", { public_address: value });
        await loadMe();
        const r = await api("POST", `/api/instances/${W.id}/key`);
        W.key = r.connection_key; W.editAddr = false; W.addrError = "";
        connectStep();
        toast("Address saved. Use the new key below.");
      } catch (err) { W.addrError = err.message; connectStep(); }
      return;
    }
    if (a === "back") { W.step = "type"; W.error = ""; return typeStep(); }
    if (a === "close") { stopWizardTimer(); return opts.onDone && opts.onDone(W.id); }
    if (a === "finish") return doneStep();
    if (a === "next") {
      W.name = $("#wn", opts.mount).value.trim();
      if ($("#wg", opts.mount)) W.group = $("#wg", opts.mount).value;
      W.mode = (opts.mount.querySelector("input[name=mode]:checked") || {}).value || "app";
      if (!W.name) { W.error = "Give the home a name."; return typeStep(); }
      W.error = "";
      if (W.mode === "direct") { W.step = "direct"; return directStep(); }
      try {
        const r = await api("POST", "/api/instances", { name: W.name, mode: W.mode, group: W.group });
        W.id = r.id; W.key = r.connection_key; W.step = "connect"; W.inst = null;
        connectStep(); poll();
      } catch (err) { W.error = err.message; typeStep(); }
      return;
    }
    if (a === "connect") {
      W.url = $("#wu", opts.mount).value.trim();
      const token = $("#wt", opts.mount).value.trim();
      const btn = $("[data-w=connect]", opts.actions);
      btn.disabled = true; btn.textContent = "Connecting…";
      try {
        const r = await api("POST", "/api/instances", { name: W.name, mode: "direct", url: W.url, token, group: W.group });
        W.id = r.id; W.error = "";
        $("#wwait", opts.mount).innerHTML = `<div class="waiting"><div class="spinner"></div><div>Connected. Reading the first status…</div></div>`;
        poll();
      } catch (err) { W.error = err.message; directStep(); }
    }
  }

  async function cancelToType() {
    stopWizardTimer();
    if (W.id) {
      const inst = await api("GET", `/api/instances/${W.id}`).catch(() => null);
      if (inst && !inst.enrolled) await api("DELETE", `/api/instances/${W.id}`).catch(() => {});
    }
    W.id = null; W.step = "type"; typeStep();
  }

  const handler = (e) => {
    const b = e.target.closest("[data-w]");
    if (b && (opts.mount.contains(b) || opts.actions.contains(b))) { e.preventDefault(); onAction(b.dataset.w); }
  };
  opts.mount.onclick = handler;
  opts.actions.onclick = handler;

  if (opts.reconnect) {
    const inst = opts.reconnect;
    W.name = inst.name; W.mode = inst.mode; W.id = inst.id;
    api("POST", `/api/instances/${inst.id}/key`).then((r) => {
      W.key = r.connection_key; W.step = "connect"; connectStep(); poll();
    }).catch((err) => set(`<p class="form-error">${esc(err.message)}</p>`, `<button class="btn plain" data-w="cancel">Close</button>`));
  } else {
    typeStep();
  }
}

// ---- dialogs and menus --------------------------------------------------------

function openDialog(title, bodyHtml, actionsHtml) {
  closeDialog();
  const scrim = document.createElement("div");
  scrim.className = "scrim";
  scrim.id = "dialog";
  scrim.innerHTML = `<div class="dialog" role="dialog" aria-modal="true" aria-labelledby="dlg-t">
    <div class="dh"><h2 id="dlg-t">${title}</h2><button class="icon-btn" data-close aria-label="Close">${ic("close")}</button></div>
    <div class="db" id="dlg-b">${bodyHtml}</div>
    <div class="da" id="dlg-a">${actionsHtml || ""}</div></div>`;
  document.body.appendChild(scrim);
  // The cross and Escape close every dialog; some do more besides, and read
  // the dialog first.
  scrim.addEventListener("click", (e) => { if (e.target.closest("[data-close]")) setTimeout(() => scrim.remove(), 0); });
  return { body: $("#dlg-b"), actions: $("#dlg-a"), close: closeDialog, el: scrim };
}
function closeDialog() { stopWizardTimer(); const d = $("#dialog"); if (d) d.remove(); }

function openAddWizard(reconnect, group) {
  const d = openDialog(reconnect ? `New connection key` : "Add a home", "", "");
  d.el.querySelector("[data-close]").onclick = () => { d.actions.querySelector("[data-w=cancel]")?.click() || closeDialog(); };
  startWizard({
    mount: d.body, actions: d.actions, reconnect, group,
    onCancel: () => { closeDialog(); refreshAll(); },
    onDone: async (id) => { closeDialog(); await refreshAll(); if (!reconnect) location.hash = `#/instance/${encodeURIComponent(id)}`; },
  });
}

function confirmDialog(title, text, okLabel, danger) {
  return new Promise((resolve) => {
    const d = openDialog(esc(title), `<p>${text}</p>`,
      `<button class="btn plain" data-r="0">Cancel</button><button class="btn ${danger ? "danger" : "filled"}" data-r="1">${esc(okLabel)}</button>`);
    d.el.addEventListener("click", (e) => {
      const b = e.target.closest("[data-r],[data-close]");
      if (!b) return;
      closeDialog();
      resolve(b.dataset.r === "1");
    });
  });
}

function promptDialog(title, label, value) {
  return new Promise((resolve) => {
    const d = openDialog(esc(title), `<div class="field"><label for="pd">${esc(label)}</label><input id="pd" maxlength="60" value="${esc(value)}"></div>`,
      `<button class="btn plain" data-r="0">Cancel</button><button class="btn filled" data-r="1">Save</button>`);
    $("#pd").focus();
    d.el.addEventListener("click", (e) => {
      const b = e.target.closest("[data-r],[data-close]");
      if (!b) return;
      const v = $("#pd").value;
      closeDialog();
      resolve(b.dataset.r === "1" ? v : null);
    });
  });
}

function closeMenu() {
  // Also the click that was waiting to close it, or it closes the next menu.
  document.removeEventListener("click", closeMenu);
  document.querySelectorAll(".popmenu").forEach((m) => m.remove());
}
function openMenu(anchor, items, head = "") {
  closeMenu();
  const m = document.createElement("div");
  m.className = "popmenu";
  m.setAttribute("role", "menu");
  m.innerHTML = (head ? `<div class="head">${head}</div>` : "") + items.map((it, i) => `<button role="menuitem" data-i="${i}" class="${it.danger ? "danger" : ""}">${ic(it.icon)}${esc(it.label)}</button>`).join("");
  document.body.appendChild(m);
  const r = anchor.getBoundingClientRect();
  m.style.top = `${Math.min(r.bottom, window.innerHeight - m.offsetHeight - 8)}px`;
  m.style.left = `${Math.max(8, Math.min(r.right, window.innerWidth - 8) - m.offsetWidth)}px`;
  m.addEventListener("click", (e) => {
    const b = e.target.closest("[data-i]");
    if (b) { closeMenu(); items[+b.dataset.i].run(); }
  });
  setTimeout(() => document.addEventListener("click", closeMenu, { once: true }), 0);
}

// ---- shell ------------------------------------------------------------------------

function counts() {
  let updates = 0, repairs = 0, backups = 0, offline = 0;
  for (const i of S.instances) {
    if (i.status) { updates += i.status.updates.length; repairs += problems(i); }
    if (i.backup_overdue) backups++;
    if (!i.online && !waiting(i)) offline++;
  }
  return { updates, repairs, backups, offline };
}

const initials = (name) => (String(name || "").split(/[\s._@-]+/).filter(Boolean).slice(0, 2).map((w) => w.charAt(0)).join("") || "?").toUpperCase();
const roleLabel = () => isAdmin() ? "Admin" : isCustomer() ? customerName() || "Customer" : "IT staff";
const customerName = () => (S.me && S.me.user && S.me.user.customer && S.me.user.customer.name) || "";

function navHtml() {
  let r = route();
  if (r === "instance") {
    const i = S.instances.find((x) => x.id === S.detailId);
    r = !isCustomer() && i && groupName(i.group) ? "customers" : "fleet";
  }
  if (r === "customer") r = "customers";
  const c = counts();
  const nav = (id, label, badge) => `<a href="#/${id}" class="${r === id ? "sel" : ""}" ${r === id ? `aria-current="page"` : ""}>${label}${badge ? `<span class="badge">${badge}</span>` : ""}</a>`;
  if (isCustomer()) return nav("fleet", "My homes", c.offline ? `${c.offline} offline` : "") + nav("updates", "Updates", c.updates) + nav("activity", "History");
  return nav("fleet", "Overview", c.offline ? `${c.offline} offline` : "") + nav("customers", "Customers") +
    nav("updates", "Updates", c.updates) + nav("repairs", "Repairs", c.repairs) + nav("activity", "Activity") + nav("settings", "Settings");
}

function renderShell() {
  const name = S.me.user.username;
  app().innerHTML = `
  <header class="appbar"><div class="appbar-in">
    <a class="brand" href="#/fleet"><img src="icon.svg" alt="">HassFleet</a>
    <nav class="navpills" id="nav-main" aria-label="Main">${navHtml()}</nav>
    <div class="gsearch" role="search">${ic("magnify", "s")}<input id="gsearch" type="search" autocomplete="off" placeholder="Search" aria-label="${isCustomer() ? "Find a home" : "Find a customer or home"}"><div class="gresults" id="gresults" hidden></div></div>
    <button class="icon-btn phone-only" data-a="search" aria-label="Search" style="margin-left:auto">${ic("magnify")}</button>
    <button class="userbtn desk-only" data-a="account" aria-haspopup="menu"><span class="initials">${esc(initials(name))}</span><span><span class="un">${esc(name)}</span><span class="ur">${esc(roleLabel())}</span></span></button>
    <button class="icon-btn phone-only" data-a="account" aria-label="Menu: settings and account" aria-haspopup="menu">${ic("menu")}</button>
  </div></header>
  <main id="page"></main>`;
  renderPage();
  // On a narrow screen the pills scroll sideways; the current one stays in view.
  const nav = $("#nav-main"), cur = nav.querySelector(".sel");
  if (cur) nav.scrollLeft = cur.offsetLeft - nav.offsetLeft - (nav.clientWidth - cur.offsetWidth) / 2;
}

function accountMenu(anchor) {
  const t = getTheme();
  const go = (h) => () => { location.hash = h; };
  const items = [
    { icon: "shield", label: "Security", run: go("#/settings/security") },
    { icon: THEME_ICON[t], label: `Theme: ${THEME_LABEL[t]}`, run: () => {
      const order = ["auto", "light", "dark"];
      const next = order[(order.indexOf(getTheme()) + 1) % order.length];
      setTheme(next); toast(`Theme: ${THEME_LABEL[next]}`);
      if (route() === "settings") renderPage();
    } },
  ];
  if (!isCustomer()) {
    items.push({ icon: "cog", label: "Settings", run: go("#/settings") });
    items.push({ icon: "star", label: "What's new", run: () => showWhatsNew(true) });
    items.push({ icon: "info", label: "About", run: go("#/settings/about") });
  }
  items.push({ icon: "logout", label: "Log out", run: logOut });
  openMenu(anchor, items, `<b>${esc(S.me.user.username)}</b>${esc(roleLabel())}`);
}

async function logOut() {
  await api("POST", "/api/logout").catch(() => {});
  S.me.logged_in = false;
  S.security = null;
  render();
}

// searchResults fills the box under the search field in the header.
function searchResults() {
  const input = $("#gsearch"), box = $("#gresults");
  if (!input || !box) return;
  const q = input.value.trim().toLowerCase();
  box.hidden = !q;
  if (!q) return;
  const customers = isCustomer() ? [] : S.groups.filter((g) => g.name.toLowerCase().includes(q)).slice(0, 5);
  const homes = byState(S.instances.filter((i) => matches(i, q))).slice(0, 8);
  box.innerHTML = customers.map((g) => `<a href="#/customers/${encodeURIComponent(g.id)}">${ic("folder")}<span><b>${esc(g.name)}</b><small>Customer · ${plural(homesOf(g.id).length, "home")}</small></span></a>`).join("") +
    homes.map(({ i, s }) => `<a href="#/instance/${encodeURIComponent(i.id)}">${house(s, 32)}<span><b>${esc(i.name)}</b><small>${esc([groupName(i.group), s.short].filter(Boolean).join(" · "))}</small></span></a>`).join("") ||
    `<div class="none">Nothing matches "${esc(input.value.trim())}".</div>`;
}

function renderPage() {
  const page = $("#page");
  if (!page) return;
  // Keep the keyboard where it was: the page is written anew.
  const a = document.activeElement, keep = a && a.id && page.contains(a) ? { id: a.id, from: a.selectionStart, to: a.selectionEnd } : null;
  const r = route();
  if (r === "fleet") page.innerHTML = isCustomer() ? myHomesPage(S.instances, S.me.user.username, S.me.user.level || "view") : overviewPage();
  else if (r === "customers") page.innerHTML = customersPage();
  else if (r === "customer") page.innerHTML = customerPage();
  else if (r === "updates") page.innerHTML = updatesPage();
  else if (r === "repairs") page.innerHTML = repairsPage();
  else if (r === "activity") page.innerHTML = activityPage();
  else if (r === "settings") page.innerHTML = settingsPage();
  else if (r === "instance") { page.innerHTML = instancePage(); drawTrends(); }
  if (keep) {
    const el = document.getElementById(keep.id);
    if (el) {
      el.focus({ preventScroll: true });
      try { if (keep.from != null) el.setSelectionRange(keep.from, keep.to); } catch (_) { /* not a text field */ }
    }
  }
}

// ---- homes: one house, a few words ---------------------------------------------------

const HOUSE = "M21.6 4.9a4 4 0 0 1 4.8 0l16 12.2a4 4 0 0 1 1.6 3.2V41a4 4 0 0 1-4 4H8a4 4 0 0 1-4-4V20.3a4 4 0 0 1 1.6-3.2z";
const GLYPH = {
  offline: `<path d="M3 3l18 18"/><path d="M8.5 8.6A6 6 0 0 0 6.6 10 4.3 4.3 0 0 0 7.5 18.5H17"/><path d="M11 6.2a6 6 0 0 1 6.9 5 3.6 3.6 0 0 1 2.6 5"/>`,
  plug: `<path d="M9 3v5"/><path d="M15 3v5"/><path d="M6 8h12v3a6 6 0 0 1-12 0z"/><path d="M12 17v4"/>`,
  up: `<path d="M12 19V6"/><path d="M6.5 11.5L12 6l5.5 5.5"/>`,
  check: `<path d="M5 12.5l4.5 4.5L19 7.5"/>`,
  disk: `<rect x="4" y="4" width="16" height="16" rx="3"/><path d="M4 14h16"/><path d="M8 17.2h.01"/>`,
  backup: `<path d="M4 12a8 8 0 1 0 2.6-5.9"/><path d="M4 4v4.5h4.5"/><path d="M12 8v4.5l3 1.8"/>`,
  battery: `<rect x="3" y="7" width="15" height="10" rx="2"/><path d="M21 10.5v3"/><path d="M6.5 10.5v3"/>`,
  restart: `<path d="M20 12a8 8 0 1 1-2.3-5.6"/><path d="M20 4v5h-5"/>`,
  wait: `<circle cx="12" cy="12" r="8"/><path d="M12 8v4l3 2"/>`,
  alert: `<path d="M12 5v8.5"/><path d="M12 18h.01"/>`,
  device: `<path d="M5 11a10 10 0 0 1 14 0"/><path d="M8.5 14.5a5 5 0 0 1 7 0"/><path d="M12 18.5h.01"/>`,
};
const house = (s, size) => `<svg class="house ${s.level}" width="${size}" height="${size}" viewBox="0 0 48 48" aria-hidden="true" focusable="false"><path class="body" d="${HOUSE}"/><g class="glyph" transform="translate(13 17) scale(0.92)">${GLYPH[s.icon]}</g></svg>`;

const plural = (n, one, many) => `${n} ${n === 1 ? one : many || one + "s"}`;
const WORDS = ["No", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten", "Eleven", "Twelve"];
const word = (n) => WORDS[n] || String(n);
const andList = (a) => a.length > 1 ? a.slice(0, -1).join(", ") + " and " + a[a.length - 1] : a[0] || "";
const whenText = (iso) => ago(iso).replace(/^(Today|Yesterday|Just)/, (m) => m.toLowerCase());
function spanText(iso) {
  const m = Math.max(1, Math.round((Date.now() - new Date(iso)) / 60000));
  if (m < 60) return plural(m, "minute");
  if (m < 2880) return plural(Math.floor(m / 60), "hour");
  return plural(Math.floor(m / 1440), "day");
}
const batteryText = (b) => b.level >= 0 ? `${b.name} at ${b.level}%` : b.name;

// waiting tells whether a home's connector has never connected.
const waiting = (i) => i.mode !== "direct" && i.enrolled === false;

// homeState is the one thing to say about a home: how bad, which glyph, a
// word for a list, a sentence, and what to do about it. The order is the
// order in which homes are listed.
function homeState(i) {
  const is = (rank, level, icon, short, head, text, action) => ({ rank, level, icon, short, head, text, action });
  const st = i.status;
  const see = (to, label) => ({ to, label });
  if (waiting(i)) return is(6, "wait", "wait", "Not connected", "Waiting for the connector",
    isCustomer() ? "Your IT team is still setting it up." : "It has not connected yet. Paste its connection key into the connector.", see("", isCustomer() ? "View details" : "See what to do"));
  if (i.restarting) return is(8, "busy", "restart", "Restarting", i.restarting.queued ? "Waiting to restart" : "Restarting", "HassFleet waits until it is running again.", see("", "View home"));
  if (i.backing_up && i.online) return is(8, "busy", "backup", "Backing up", i.backing_up.queued ? "Waiting to back up" : "Making a backup", "You can leave this page; it goes on by itself.", see("backups", "View backups"));
  if (!i.online) return is(0, "bad", "offline", "Offline", i.last_ok ? `Offline for ${spanText(i.last_ok)}` : "Offline",
    `${i.last_ok ? `Last seen ${whenText(i.last_ok)}. ` : ""}Check that it has power and internet.`, see("", isCustomer() ? "View details" : "See what to check"));
  if (i.last_error) return is(1, "bad", "alert", "Error", "Something is wrong", i.last_error, see("", "View home"));
  if (i.updating) return is(8, "busy", "up", "Updating", "Installing updates", "It can restart while it does.", see("updates", "View updates"));
  if (i.not_running) return is(8, "busy", "restart", "Starting", "Not running yet", "It answers, but Home Assistant is still starting or stopping.", see("", "View home"));
  if (!st) return is(8, "busy", "wait", "Reading", "Reading its status", "The first numbers are here in a moment.", see("", "View home"));
  const disk = diskPct(i);
  const full = () => is(3, "warn", "disk", `Disk ${disk}% full`, `Disk is ${disk}% full`, "Backups and updates can fail when the disk fills up.", see("health", "See disk use"));
  if (disk !== null && disk >= DISK_FULL) return full();
  const failed = st.failed_entries || [];
  if (failed.length) return is(2, "warn", "plug", "Needs a fix", failed.length === 1 ? "One integration did not set up" : `${failed.length} integrations did not set up`,
    failed[0].reason ? `${failed[0].title || failed[0].domain} reported: “${failed[0].reason.replace(/[.!?]+$/, "")}”.` : `${failed[0].title || failed[0].domain} is not working.`, see("repairs", "Look at the repair"));
  if (st.issues.length) return is(2, "warn", "plug", "Needs a fix", st.issues.length === 1 ? "One repair to look at" : `${st.issues.length} repairs to look at`, st.issues[0].title, see("repairs", "Look at the repair"));
  const b = st.backup;
  if (i.backup_overdue) return is(4, "warn", "backup", "No backup", b && b.last_backup ? `No backup for ${spanText(b.last_backup)}` : "No backup yet",
    b && b.last_backup ? `The last good backup was made ${whenText(b.last_backup)}.` : "There is no backup of this home yet.", canBackupNow(i) ? { backup: true, label: "Back up now" } : see("backups", "See backups"));
  const h = st.health;
  if (h && h.low_battery.length) return is(5, "warn", "battery", "Low battery", h.low_battery.length === 1 ? "One battery is low" : `${h.low_battery.length} batteries are low`,
    andList(h.low_battery.slice(0, 3).map(batteryText)) + ".", see("health", "See the sensors"));
  if (h && h.unavailable.length) return is(5, "warn", "device", plural(h.unavailable.length, "device") + " down", `${plural(h.unavailable.length, "device")} not responding`,
    andList(h.unavailable.slice(0, 3).map((d) => d.name)) + ".", see("health", "See the devices"));
  if (disk !== null && disk >= 80) return full();
  const ups = st.not_running ? [] : st.updates;
  if (ups.length) {
    const core = ups.find((u) => u.kind === "core");
    const here = ups.some((u) => u.can_install);
    return is(7, "info", "up", plural(ups.length, "update"), here ? `${plural(ups.length, "update")} ${ups.length === 1 ? "is" : "are"} ready` : `${plural(ups.length, "update")} to install on the device`,
      core ? `Includes Home Assistant Core ${core.latest}.` : `${andList(ups.slice(0, 2).map((u) => u.title))}${ups.length > 2 ? " and more" : ""}.`, see("updates", "Review updates"));
  }
  return is(9, "ok", "check", "All good", "Everything is working",
    `Online and up to date.${b && b.available && b.last_backup ? ` Backed up ${whenText(b.last_backup)}.` : ""}`, see("", "View home"));
}

// byName puts numbered names in order: Room 2 before Room 10.
const byName = (a, b) => a.name.localeCompare(b.name, undefined, { numeric: true });

// category is which of the four counts on the overview a state belongs to.
const category = (s) => s.level === "bad" && s.icon === "offline" ? "offline" : s.level === "info" ? "updates" : s.level === "ok" || s.level === "busy" ? "ok" : "fix";
const needsLook = (s) => category(s) !== "ok";
const byState = (list) => list.map((i) => ({ i, s: homeState(i) })).sort((a, b) => a.s.rank - b.s.rank || byName(a.i, b.i));
const homesOf = (gid) => S.instances.filter((i) => gid === "none" ? !groupName(i.group) : i.group === gid);
const matches = (i, q) => !q || i.name.toLowerCase().includes(q) || groupName(i.group).toLowerCase().includes(q);
const filterText = (key) => (S.filters[key] || "").trim().toLowerCase();
const filterBox = (key, label) => `<label class="fbox">${ic("magnify", "s")}<input id="f-${key}" data-filter="${key}" type="search" autocomplete="off" placeholder="${esc(label)}" aria-label="${esc(label)}" value="${esc(S.filters[key] || "")}"></label>`;
const noMatch = (q) => `<div class="card"><div class="nomatch">No home or customer matches "${esc(q)}".</div></div>`;

// gotoBtn leads to a part of a home's page.
const gotoBtn = (i, a, cls) => `<a class="btn ${cls}" href="#/instance/${encodeURIComponent(i.id)}" data-a="goto" data-id="${esc(i.id)}" data-to="${a.to || ""}">${esc(a.label)}</a>`;
const actionBtn = (i, s, cls) => s.action.backup ? `<button class="btn ${cls}" data-a="backup" data-id="${esc(i.id)}">${esc(s.action.label)}</button>` : gotoBtn(i, s.action, cls);
const menuBtn = (i) => `<button class="icon-btn" data-a="row-menu" data-id="${esc(i.id)}" aria-label="Actions for ${esc(i.name)}" aria-haspopup="menu">${ic("dots")}</button>`;

// homeRow is a home on one line.
function homeRow({ i, s }, withCustomer = true) {
  const st = i.status;
  const h = healthSummary(i);
  const meta = [
    withCustomer && groupName(i.group),
    st && st.version && !st.not_running ? `Home Assistant ${st.version}` : "",
    st && st.backup.available && st.backup.last_backup ? `backed up ${whenText(st.backup.last_backup)}` : "",
    h && h.level !== "ok" && s.level !== "warn" ? h.text : "",
    !isCustomer() && i.mode ? MODE_LABEL[i.mode] || i.mode : "",
    !i.online && i.last_ok ? `seen ${whenText(i.last_ok)}` : "",
  ].filter(Boolean).join(" · ");
  return `<div class="hrow"><a class="main" href="#/instance/${encodeURIComponent(i.id)}">${house(s, 36)}<span class="txt"><span class="t1">${esc(i.name)}</span><span class="t2">${esc(sentence(meta))}</span></span>
    <span class="state lv-${s.level}">${esc(s.short)}</span></a>${menuBtn(i)}</div>`;
}

// homeList keeps a long list short: the homes that need something are shown,
// the ones that are fine are folded away.
function homeList(list, key, withCustomer = true, open = false) {
  const items = byState(list);
  const fine = items.filter((x) => x.s.level === "ok");
  if (open || items.length <= 8 || !fine.length) return `<div class="card">${items.map((x) => homeRow(x, withCustomer)).join("")}</div>`;
  const rest = items.filter((x) => x.s.level !== "ok");
  return `<div class="card">${rest.map((x) => homeRow(x, withCustomer)).join("")}
    <details class="fold" data-key="${esc(key)}" ${S.open.has(key) ? "open" : ""}><summary>${house({ level: "ok", icon: "check" }, 36)}<span class="txt">${plural(fine.length, "home")} working fine</span><span class="chev">${ic("chevron")}</span></summary>
      ${fine.map((x) => homeRow(x, withCustomer)).join("")}</details></div>`;
}

// ---- overview ------------------------------------------------------------------------

function emptyFleet() {
  if (!canAdd()) return `<div class="page narrow"><div class="card"><h2>No homes yet</h2>
    <div class="card-content"><p class="muted">No Home Assistant has been shared with you yet. Ask an admin to give you access.</p></div></div></div>`;
  return `<div class="page narrow"><div class="card"><h2>No homes yet</h2>
    <div class="card-content"><p class="muted">Add your first Home Assistant. A short guide walks you through it.</p></div>
    <div class="card-actions">${isAdmin() ? `<a class="btn plain" href="#/customers">Customers</a>` : "<span></span>"}<div class="right"><button class="btn filled" data-a="add">${ic("plus", "xs")}Add a home</button></div></div></div></div>`;
}

const dateLine = (time) => new Date().toLocaleDateString("en-GB", { weekday: "long", day: "numeric", month: "long" }) +
  (time ? `, ${new Date().toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" })}` : "");

function overviewPage() {
  if (!S.instances.length) return emptyFleet();
  const homes = byState(S.instances);
  const n = { offline: 0, fix: 0, updates: 0, ok: 0 };
  for (const x of homes) n[category(x.s)]++;
  const need = homes.length - n.ok, total = homes.length;
  const name = sentence(S.me.user.username);
  const title = !need ? (total === 1 ? "Your home is fine" : `All ${total} homes are fine`) : `${word(need)} ${need === 1 ? "home needs" : "homes need"} a look`;
  const lead = !need ? "Nothing needs you right now." :
    `${n.offline ? `${word(n.offline)} ${n.offline === 1 ? "is" : "are"} offline right now. ` : ""}${n.ok ? `The other ${n.ok === 1 ? "one" : word(n.ok).toLowerCase()} of your ${total} homes ${n.ok === 1 ? "is" : "are"} fine.` : ""}`;
  const some = S.instances.some((i) => can(i, "update"));
  const tile = (key, level, icon, count, label) => `<button type="button" class="tile ${level}" data-a="tile" data-tile="${key}" aria-pressed="${S.tile === key}">${house({ level, icon }, 48)}<span><b>${count}</b><span>${label}</span></span></button>`;
  const q = filterText("overview");
  let body;
  if (q || S.tile) {
    const list = homes.filter((x) => matches(x.i, q) && (!S.tile || category(x.s) === S.tile));
    const groups = q && !S.tile ? S.groups.filter((g) => g.name.toLowerCase().includes(q)) : [];
    body = (groups.length ? `<div class="card">${groups.map(customerRow).join("")}</div>` : "") +
      (list.length ? homeList(list.map((x) => x.i), "ov-match", true, true) : groups.length ? "" : q ? noMatch(q) : `<div class="card"><div class="nomatch">No home is in this group now.</div></div>`);
  } else {
    body = attention(homes) + customersSection();
  }
  return `<div class="page">
    <div class="phead"><div><p class="eyebrow">${esc(dateLine(true))}</p><h1>${esc(title)}, ${esc(name)}</h1><p class="lead">${esc(lead)}</p></div>
      <div class="actions">
        ${some ? `<button class="btn outlined" data-a="check-all">${ic("refresh", "s")}Check all now</button>` : ""}
        ${canAdd() ? `<button class="btn filled" data-a="add">${ic("plus", "s")}Add a home</button>` : ""}
        ${some ? `<button class="icon-btn ring" data-a="more-homes" aria-label="Back up or restart several homes" title="Back up or restart several homes" aria-haspopup="menu">${ic("dots")}</button>` : ""}
      </div></div>
    <div class="tiles" role="group" aria-label="Show homes by status">
      ${tile("offline", "bad", "offline", n.offline, "offline")}
      ${tile("fix", "warn", "plug", n.fix, "to fix")}
      ${tile("updates", "info", "up", n.updates, "with updates")}
      ${tile("ok", "ok", "check", n.ok, "all good")}
    </div>
    ${total > 6 ? filterBox("overview", "Search homes and customers") : ""}
    ${body}
  </div>`;
}

// attention lists what needs doing, most urgent first, and what is going on.
function attention(homes) {
  const list = homes.filter((x) => needsLook(x.s));
  const busy = homes.filter((x) => x.s.level === "busy");
  const shown = S.showAll.attention || list.length <= 10 ? list : list.slice(0, 9);
  const card = ({ i, s }, n) => `<article class="att ${s.level === "bad" ? "bad" : ""} ${n ? "fold-phone" : ""}">
    <div class="att-head">${house(s, 60)}<div><h3><a href="#/instance/${encodeURIComponent(i.id)}">${esc(i.name)}</a></h3><p class="who">${esc(groupName(i.group) || MODE_LABEL[i.mode] || "")}</p><p class="what phone-only lv-${s.level}">${esc(s.head)}</p></div><span class="go">${ic("arrow")}</span></div>
    <div class="att-body"><p class="what wide-only lv-${s.level}">${esc(s.head)}</p><p class="clamp">${esc(s.text)}</p>${actionBtn(i, s, s.level === "bad" ? "filled" : "outlined")}</div></article>`;
  return (list.length ? `<div class="section-h"><div><h2>Needs attention</h2><p>Most urgent first</p></div></div>
    <div class="grid">${shown.map(card).join("")}</div>
    ${list.length > shown.length ? `<div><button class="btn outlined" data-a="show-all" data-key="attention">Show all ${list.length}</button></div>` : ""}` : "") +
    (busy.length ? `<div class="section-h"><div><h2>In progress</h2></div></div><div class="card">${busy.map((x) => homeRow(x)).join("")}</div>` : "");
}

// ---- customers -----------------------------------------------------------------------

// customerList is every customer with its homes, problems first.
function customerList() {
  return S.groups.map((g) => ({ g, homes: byState(homesOf(g.id)) }))
    .sort((a, b) => (a.homes.length ? a.homes[0].s.rank : 9) - (b.homes.length ? b.homes[0].s.rank : 9) || byName(a.g, b.g));
}

function customerChip(homes) {
  const off = homes.filter((x) => category(x.s) === "offline").length;
  const check = homes.filter((x) => needsLook(x.s)).length;
  if (off) return `<span class="chip bad">${off} offline</span>`;
  if (check) return `<span class="chip warn">${check} to check</span>`;
  return homes.length ? `<span class="chip ok">${ic("check", "xs")}All good</span>` : `<span class="chip">No homes yet</span>`;
}

function customerCard({ g, homes }) {
  let shown = [...homes];
  if (shown.length > 8) shown = shown.slice(0, 8);
  else shown.sort((a, b) => byName(a.i, b.i));
  const more = homes.length - shown.length;
  const href = `#/customers/${encodeURIComponent(g.id)}`;
  return `<article class="cust">
    <div class="cust-h"><div><h3><a href="${href}">${esc(g.name)}</a></h3><p>${plural(homes.length, "home")}</p></div>${customerChip(homes)}</div>
    ${homes.length ? `<div class="houses">${shown.map(({ i, s }) => `<a class="hs" href="#/instance/${encodeURIComponent(i.id)}"><span class="hs-pic">${house(s, 50)}</span><b>${esc(i.name)}</b><span class="s lv-${s.level}">${esc(s.short)}</span></a>`).join("")}</div>` : ""}
    <div class="cust-foot"><a href="${href}">Open ${esc(g.name)} ${ic("arrow", "s")}</a>${more ? `<span class="muted small">+${more} more</span>` : ""}</div>
  </article>`;
}

function customerRow(g) {
  const homes = byState(homesOf(g.id));
  return `<div class="hrow"><a class="main" href="#/customers/${encodeURIComponent(g.id)}">${house(homes.length ? homes[0].s : { level: "wait", icon: "wait" }, 36)}
    <span class="txt"><span class="t1">${esc(g.name)}</span><span class="t2">${plural(homes.length, "home")}</span></span>${customerChip(homes)}</a></div>`;
}

// customerCards shows cards for the customers that need something. With many
// customers the others take one line each.
function customerCards(list, key) {
  const many = list.length > 6;
  const quiet = (x) => !x.homes.some((h) => needsLook(h.s) || h.s.level === "busy");
  let cards = many ? list.filter((x) => !quiet(x)) : list;
  const rows = many ? list.filter(quiet) : [];
  const total = cards.length;
  if (!S.showAll[key] && cards.length > 10) cards = cards.slice(0, 9);
  const add = isAdmin() ? `<button type="button" class="add-card" data-u="g-add">${ic("plus")}Add a customer<span>Then connect their first home</span></button>` : "";
  return `${cards.length || (add && !many) ? `<div class="grid">${cards.map(customerCard).join("")}${many ? "" : add}</div>` : ""}
    ${total > cards.length ? `<div><button class="btn outlined" data-a="show-all" data-key="${esc(key)}">Show all ${total}</button></div>` : ""}
    ${rows.length ? `<div class="card">${rows.map((x) => customerRow(x.g)).join("")}</div>` : ""}
    ${many && add ? `<div><button class="btn outlined" data-u="g-add">${ic("plus", "s")}Add a customer</button></div>` : ""}`;
}

// customersSection is the part of the overview below what needs attention.
function customersSection() {
  if (!S.groups.length) return `<div class="section-h"><div><h2>All homes</h2></div>${isAdmin() ? `<button class="btn plain" data-u="g-add">${ic("plus", "s")}Add a customer</button>` : ""}</div>${homeList(S.instances, "ov-all")}`;
  const loose = homesOf("none");
  return `<div class="section-h" id="customers"><div><h2>Customers</h2><p>${plural(S.groups.length, "customer")}, ${plural(S.instances.length, "home")}. Each house is one Home Assistant.</p></div></div>
    ${customerCards(customerList(), "ov-customers")}
    ${loose.length ? `<div class="section-h"><div><h2>Without a customer</h2></div></div>${homeList(loose, "ov-loose", false)}` : ""}`;
}

function customersPage() {
  const q = filterText("customers");
  const list = customerList().filter((x) => !q || x.g.name.toLowerCase().includes(q) || x.homes.some((h) => h.i.name.toLowerCase().includes(q)));
  const loose = homesOf("none").filter((i) => matches(i, q));
  let body;
  if (!S.groups.length) {
    body = `<div class="card"><h2>No customers yet</h2><div class="card-content"><p class="muted">A customer bundles homes. Their own people can get a sign-in that shows only those homes.</p></div>
      ${isAdmin() ? `<div class="card-actions"><span></span><div class="right"><button class="btn filled" data-u="g-add">${ic("plus", "xs")}Add a customer</button></div></div>` : ""}</div>${loose.length ? `<div class="section-h"><div><h2>Homes</h2></div></div>${homeList(loose, "cu-loose", false)}` : ""}`;
  } else {
    body = `${list.length ? customerCards(list, "cu-all") : loose.length ? "" : noMatch(q)}
      ${loose.length ? `<div class="section-h"><div><h2>Without a customer</h2></div></div>${homeList(loose, "cu-loose", false)}` : ""}`;
  }
  return `<div class="page">
    <div class="phead"><div><h1>Customers</h1><p class="lead">${plural(S.groups.length, "customer")}, ${plural(S.instances.length, "home")}.</p></div>
      <div class="actions">${isAdmin() && S.groups.length ? `<button class="btn filled" data-u="g-add">${ic("plus", "s")}Add a customer</button>` : ""}</div></div>
    ${S.groups.length > 3 || S.instances.length > 8 ? filterBox("customers", "Search customers and homes") : ""}
    ${body}</div>`;
}

// homeCard is a home on its customer's page.
function homeCard({ i, s }) {
  const st = i.status;
  const disk = diskPct(i);
  const backup = st && st.backup.available ? (st.backup.last_backup ? ago(st.backup.last_backup) : "None yet") : "–";
  const why = !canOpenThrough(i) && !haURL(i) ? openWhy(i) : null;
  return `<article class="hcard">
    <div class="band ${s.level}">${house(s, 62)}<div><h3><a href="#/instance/${encodeURIComponent(i.id)}">${esc(i.name)}</a></h3><p class="lv-${s.level}">${esc(s.head)}</p></div>${menuBtn(i)}</div>
    <div class="hcard-body"><p>${esc(s.text)}</p>
      <dl class="facts-dl"><div><dt>Connection</dt><dd>${waiting(i) ? "Not yet" : i.online ? "Online" : "Offline"}</dd></div><div><dt>Last backup</dt><dd class="${i.backup_overdue ? "err-text" : ""}">${esc(backup)}</dd></div>${disk === null ? "" : `<div><dt>Disk used</dt><dd>${disk}%</dd></div>`}</dl>
      <div class="btns">${actionBtn(i, s, s.level === "info" || s.level === "bad" ? "filled block" : "outlined block")}${openButton(i, "plain block")}${why ? `<p class="why">${esc(why.text)} ${why.step}</p>` : ""}</div>
    </div></article>`;
}

function customerPage() {
  const none = S.custId === "none";
  const g = none ? { id: "none", name: "Without a customer" } : S.groups.find((x) => x.id === S.custId);
  if (!g) return `<div class="page narrow"><div class="card"><div class="empty">This customer no longer exists. <a href="#/customers">Back to Customers</a></div></div></div>`;
  const homes = byState(homesOf(g.id));
  if (S.custPreview && !none) {
    const ids = homes.map((x) => x.i);
    const theirs = ((S.users && S.users.users) || []).some((u) => u.role === "customer" && u.customer === g.id && u.level === "update");
    return `<div class="page" style="padding-bottom:0"><div class="banner info">${ic("eye")}<span class="grow">This is what <b>${esc(g.name)}</b>'s people see. Nothing here can be pressed.</span><a class="btn outlined" href="#/customers/${encodeURIComponent(g.id)}">Back to ${esc(g.name)}</a></div></div>
      <div inert>${myHomesPage(ids, "", theirs || g.sso_level === "update" ? "update" : "view", g)}</div>`;
  }
  const off = homes.filter((x) => category(x.s) === "offline").length, look = homes.filter((x) => needsLook(x.s) && category(x.s) !== "offline").length;
  const later = homes.filter((x) => waiting(x.i)).length;
  const lead = !homes.length ? "No homes yet." : [
    off ? `${word(off)} of ${plural(homes.length, "home")} ${off === 1 ? "is" : "are"} offline.` :
      later ? `${word(later)} of ${plural(homes.length, "home")} ${later === 1 ? "has" : "have"} not connected yet.` : homes.length === 1 ? "The home is online." : `All ${homes.length} homes are online.`,
    look ? `${word(look)} ${homes.length > 1 ? "of them " : ""}${look === 1 ? "needs" : "need"} a look.` : "",
  ].join(" ");
  const q = filterText("customer");
  const shown = homes.filter((x) => matches(x.i, q));
  const big = homes.length <= 6 ? shown : shown.filter((x) => x.s.level !== "ok").slice(0, 9);
  const fine = shown.filter((x) => !big.includes(x));
  const real = !none && isAdmin();
  return `<div class="page">
    <p class="crumbs"><a href="#/customers">Customers</a> / ${esc(g.name)}</p>
    <div class="phead"><div><h1>${esc(g.name)}</h1><p class="lead">${esc(lead)}</p></div>
      <div class="actions">
        ${real ? `<a class="btn outlined" href="#/customers/${encodeURIComponent(g.id)}/preview">${ic("eye", "s")}See what they see</a>` : ""}
        ${isAdmin() || g.access === "manage" ? `<button class="btn outlined" data-a="add-home" data-group="${none ? "" : esc(g.id)}">${ic("plus", "s")}Add a home</button>` : ""}
        ${real ? `<button class="btn filled" data-u="invite-cust" data-id="${esc(g.id)}">${ic("person", "s")}Invite someone</button>
        <button class="icon-btn ring" data-a="customer-menu" data-id="${esc(g.id)}" aria-label="More for ${esc(g.name)}" aria-haspopup="menu">${ic("dots")}</button>` : ""}
      </div></div>
    ${homes.length > 6 ? filterBox("customer", "Search these homes") : ""}
    ${big.length ? `<div class="grid">${big.map(homeCard).join("")}</div>` : ""}
    ${fine.length ? `<div class="card">${fine.map((x) => homeRow(x, false)).join("")}</div>` : ""}
    ${q && !shown.length ? noMatch(q) : ""}
    ${real ? `<div class="cards">${peopleCard(g)}${customerForm(g)}</div>` : ""}
    ${homes.length ? happened(homes.map((x) => x.i), 8, true) : ""}
  </div>`;
}

// peopleCard: who of this customer can sign in.
function peopleCard(g) {
  const u = S.users;
  if (!u) return `<section class="card"><h2>People with access</h2><div class="empty">Loading…</div></section>`;
  const people = u.users.filter((x) => x.role === "customer" && customerOf(x).id === g.id);
  const invites = u.invites.filter((x) => x.role === "customer" && customerOf(x).id === g.id);
  const rows = people.map((x) => `<div class="li person"><span class="initials soft">${esc(initials(x.username))}</span>
      <div class="txt"><span class="t1">${esc(x.username)}</span><span class="t2">${signInText(x)}</span></div>
      <div class="row-actions"><span class="small">${LEVEL_TEXT[customerOf(x).level] || ""}</span>
        ${x.managed_by_sso ? "" : `<button class="btn plain" data-u="edit" data-id="${esc(x.id)}">Change</button>`}
        <button class="icon-btn" data-u="menu" data-id="${esc(x.id)}" aria-label="More for ${esc(x.username)}" aria-haspopup="menu">${ic("dots")}</button></div></div>`).join("") +
    invites.map((iv) => `<div class="li person"><span class="avatar-ic">${ic("mail")}</span>
      <div class="txt"><span class="t1">Invite link, not used yet</span><span class="t2">Made by ${esc(iv.by)} · expires ${esc(until(iv.expires))}</span></div>
      <div class="row-actions"><span class="small">${LEVEL_TEXT[customerOf(iv).level] || ""}</span><button class="btn plain" data-u="withdraw" data-id="${esc(iv.id)}">Withdraw</button></div></div>`).join("");
  return `<section class="card"><h2>People with access</h2><div class="card-content"><p class="muted" style="margin:0">They see only ${esc(g.name)}'s homes.</p></div>
    ${rows ? `<div>${rows}</div>` : `<div class="empty">Nobody yet. Invite someone, or give their group a sign-in through single sign-on.</div>`}
    <div class="card-actions"><span class="muted">Your IT team always has access and is not listed here.</span><div class="right"><button class="btn outlined" data-u="invite-cust" data-id="${esc(g.id)}">${ic("plus", "xs")}Invite</button></div></div></section>`;
}

// draftOf is what the customer's form shows: what was typed, or what is saved.
function draftOf(g) {
  if (S.custDraft && S.custDraft.id === g.id) return S.custDraft;
  return { id: g.id, allow_open: !!g.allow_open, alert_emails: [...(g.alert_emails || [])], sso_group: g.sso_group || "", sso_level: g.sso_level || "view", external_id: g.external_id || "", typed: "" };
}
function readCustomerForm() {
  const f = $("#cust-form");
  if (!f) return S.custDraft;
  const g = S.groups.find((x) => x.id === f.dataset.id);
  if (!g) return null;
  const old = draftOf(g);
  return (S.custDraft = { id: g.id, allow_open: $("#c-open", f).checked, alert_emails: old.alert_emails, typed: $("#c-mail", f).value,
    sso_group: $("#c-sso", f).value, sso_level: $("#c-level", f).value, external_id: $("#c-ext", f).value });
}

function customerForm(g) {
  const d = draftOf(g);
  const mail = S.notify && !S.notify.mail_enabled;
  const sso = S.me.sso && S.me.sso.enabled;
  return `<form class="card" id="cust-form" data-id="${esc(g.id)}" novalidate><h2>Access and alerts</h2><div class="card-content">
      <label class="check"><input type="checkbox" id="c-open" ${d.allow_open ? "checked" : ""}>Let their people open their homes</label>
      <p class="muted small" style="margin:0 0 16px">The home's owner must still allow it in the connector, and Home Assistant still asks for its own login.</p>
      <h3 style="margin:0 0 4px">Alert e-mails</h3>
      <p class="muted small" style="margin:0 0 10px">Offline, back online and backup alerts, about these homes only.</p>
      ${d.alert_emails.length ? `<ul class="chips">${d.alert_emails.map((m, n) => `<li><span>${esc(m)}</span><button type="button" class="icon-btn" data-a="mail-del" data-n="${n}" aria-label="Remove ${esc(m)}">${ic("close", "s")}</button></li>`).join("")}</ul>` : ""}
      <div class="field"><div class="add-row"><input id="c-mail" type="email" maxlength="200" placeholder="name@example.com" aria-label="Add an e-mail address" value="${esc(d.typed)}"><button type="button" class="btn outlined" data-a="mail-add">Add</button></div>
        ${mail ? `<span class="hint warn-text">Switch on e-mail under <a href="#/settings/notifications">Settings › Notifications</a>, or nothing is sent.</span>` : ""}</div>
      <h3 style="margin:8px 0 8px">Single sign-on</h3>
      ${sso ? "" : `<p class="muted small" style="margin:0 0 10px">Single sign-on is off. Set it up under <a href="#/settings/sso">Settings › Single sign-on</a>.</p>`}
      <div class="field"><label for="c-sso">Group at the sign-in provider</label><input id="c-sso" maxlength="200" value="${esc(d.sso_group)}" spellcheck="false" autocomplete="off"><span class="hint">Members of this group are this customer's people. Leave empty for none.</span></div>
      <div class="field"><label for="c-level">What they may do after signing in that way</label><select id="c-level" class="select"><option value="view" ${d.sso_level !== "update" ? "selected" : ""}>Can view only</option><option value="update" ${d.sso_level === "update" ? "selected" : ""}>Can view and update</option></select></div>
      <div class="field"><label for="c-ext">External ID</label><input id="c-ext" maxlength="200" value="${esc(d.external_id)}" spellcheck="false" autocomplete="off"><span class="hint">This customer's ID in another system, such as your website or invoicing.</span></div>
    </div><div class="card-actions"><span></span><div class="right"><button class="btn filled" type="submit">Save</button></div></div></form>`;
}

async function saveCustomer() {
  const d = readCustomerForm();
  if (!d) return;
  const typed = d.typed.trim();
  if (typed && !addEmail()) return;
  const { allow_open, alert_emails, sso_group, sso_level, external_id } = S.custDraft;
  await api("PATCH", `/api/groups/${encodeURIComponent(d.id)}`, { allow_open, alert_emails, sso_group: sso_group.trim(), sso_level, external_id: external_id.trim() });
  S.custDraft = null;
  await loadInstances();
  toast("Saved");
}

// addEmail moves the typed address to the list; false when it is not one.
function addEmail() {
  const d = readCustomerForm();
  if (!d) return false;
  const m = d.typed.trim();
  if (!m) return false;
  if (!/^[^\s@,;<>]+@[^\s@,;<>]+$/.test(m)) { toast("That is not an e-mail address."); return false; }
  if (!d.alert_emails.includes(m)) d.alert_emails = [...d.alert_emails, m];
  d.typed = "";
  return true;
}

// ---- the customer's own view ---------------------------------------------------------

// happened is the latest events of these homes.
function happened(homes, max, withUser) {
  const ids = new Set(homes.map((i) => i.id));
  const list = S.events.filter((e) => ids.has(e.instance_id)).slice(0, max);
  return `<section class="card"><h2>What happened lately</h2>${list.length ? list.map((e) => `<div class="li short"><div class="txt"><span class="when">${esc(ago(e.at))}</span><span class="t1">${esc(e.instance ? `${e.instance}: ` : "")}${esc(e.text)}</span>${withUser && e.user ? `<span class="t2">${esc(e.user)}</span>` : ""}</div></div>`).join("") : `<div class="empty">Nothing yet.</div>`}
    ${list.length ? `<div class="card-actions"><span></span><div class="right"><a class="btn plain" href="#/activity">Show more</a></div></div>` : ""}</section>`;
}

// myHomesPage is what a customer's own people see. An admin can look at it
// for one customer (preview), where nothing can be pressed.
function myHomesPage(list, name, level, preview) {
  const homes = byState(list);
  const off = homes.filter((x) => category(x.s) === "offline");
  const mayUpdate = level === "update";
  const inAll = (l) => andList(l.slice(0, 3).map((x) => x.i.name)) + (l.length > 3 ? " and more" : "");
  const ups = homes.filter((x) => x.i.status && !x.i.status.not_running && x.i.status.updates.some((u) => u.can_install));
  const look = homes.filter((x) => x.s.level === "warn" || (x.s.level === "bad" && category(x.s) !== "offline"));
  // An account made by single sign-on may be named after its e-mail address.
  const hello = `Hello${name ? ` ${sentence(name.split("@")[0])}` : ""}. `;
  const later = homes.filter((x) => waiting(x.i)).length;
  const title = hello + (!homes.length ? "No homes yet." : off.length ? (off.length === 1 ? `${off[0].i.name} is offline.` : `${off.length} of your homes are offline.`) :
    later === homes.length ? (later === 1 ? "Your home is being set up." : "Your homes are being set up.") : later ? "Your connected homes are online." : homes.length === 1 ? "Your home is online." : "All your homes are online.");
  const lead = [
    ups.length ? (mayUpdate ? `You can install updates in ${inAll(ups)}.` : `Updates are ready in ${inAll(ups)}.`) : "",
    look.length ? `There is ${ups.length ? "also " : ""}something to look at in ${inAll(look)}.` : "",
    !homes.length ? "Your IT team adds them." : !ups.length && !look.length && !off.length ? "There is nothing you need to do." : "",
  ].filter(Boolean).join(" ");
  const q = preview ? "" : filterText("mine");
  const shown = homes.filter((x) => matches(x.i, q));
  // Many homes: cards for the most urgent ones, one line for each of the rest.
  const big = homes.length <= 6 ? shown : shown.filter((x) => x.s.level !== "ok").slice(0, 6);
  const fine = shown.filter((x) => !big.includes(x));
  const card = ({ i, s }) => {
    // Also next to something else to look at: the headline offers it.
    const install = mayUpdate && (s.level === "info" || s.level === "warn") && !i.status.not_running && i.status.updates.some((u) => u.can_install && !u.in_progress);
    // In the preview, what an admin can open is what they can when it is allowed for them.
    const open = preview ? !!preview.allow_open && canOpenThrough(i) : canOpenThrough(i);
    const why = preview || open ? null : openWhy(i);
    return `<article class="home-wide ${s.level}">${house(s, 80)}
      <div class="mid"><h2><a href="#/instance/${encodeURIComponent(i.id)}">${esc(i.name)}</a></h2><p class="what lv-${s.level}">${esc(s.head)}</p><p>${esc(s.level !== "warn" ? s.text : `${/[.!?]$/.test(s.text) ? s.text : `${s.text}.`} Your IT team can see this too.`)}</p></div>
      <div class="side">
        ${install ? `<button class="btn filled block" data-a="install" data-id="${esc(i.id)}" ${i.online ? "" : "disabled"}>${ic("up", "s")}Install updates</button>` : ""}
        ${gotoBtn(i, { to: s.action.to, label: install ? "See what changes" : "View details" }, install ? "plain block" : "outlined block")}
        ${open ? `<button class="btn plain block" data-a="open-through" data-id="${esc(i.id)}">${ic("open", "xs")}Open Home Assistant</button>` : why ? `<p class="why">${esc(why.text)} ${why.step}</p>` : ""}
      </div></article>`;
  };
  return `<div class="page">
    <div class="phead"><div><p class="eyebrow">${esc(dateLine(false))}</p><h1>${esc(title)}</h1><p class="lead">${esc(lead)}</p></div></div>
    <div class="view-grid">
      <div class="stack">
        ${homes.length > 6 && !preview ? filterBox("mine", "Search your homes") : ""}
        ${big.map(card).join("")}
        ${fine.length ? `<div class="card">${fine.map((x) => homeRow(x, false)).join("")}</div>` : ""}
        ${q && !shown.length ? `<div class="card"><div class="nomatch">No home matches "${esc(q)}".</div></div>` : ""}
      </div>
      <div class="stack">
        ${preview ? `<section class="card"><h2>What happened lately</h2><div class="empty">Their own history shows here, without staff names or addresses.</div></section>` : happened(list, 4, false)}
        <section class="help"><h2>Need a hand?</h2><p>Your IT team looks after these homes with you. Get in touch with them for help, or to add or remove people.</p></section>
      </div>
    </div></div>`;
}

function updatesCard(i, titlePrefix) {
  const st = i.status;
  const unpicked = S.pickedUpdates[i.id] || new Set();
  const title = `${titlePrefix ? esc(i.name) + " · " : ""}Updates`;
  const onPage = titlePrefix === undefined; // the home's own page has a heading with its house
  if (!st) {
    return `<section class="card wide"><h2>${title}</h2><div class="empty">${i.online ? "Reading status…" : waiting(i) ? "Shown once the home has connected." : "Shown again when the home is online."}</div></section>`;
  }
  if (st.not_running) {
    return `<section class="card wide"><h2>${title}</h2><div class="empty">Shown when Home Assistant is running.</div></section>`;
  }
  if (!st.updates.length) {
    return `<section class="card wide"><h2>${title}</h2><div class="li short"><span class="avatar-ic blue">${ic("ok")}</span><div class="txt"><div class="t1">Everything is up to date</div><div class="t2">Checked ${esc(ago(st.checked_at))}</div></div></div></section>`;
  }
  const iconFor = { core: "chip", os: "fleet", supervisor: "fleet", app: "pkg", other: "puzzle" };
  const kindLabel = { core: "Core", os: "Operating system", supervisor: "Supervisor", app: "App", other: "Integration or device" };
  const notes = (u) => (u.release_url && /^https:\/\//.test(u.release_url) ? ` · <a href="${esc(u.release_url)}" target="_blank" rel="noopener">release notes</a>` : "");
  const here = st.updates.filter((u) => u.can_install), there = st.updates.filter((u) => !u.can_install);
  const items = here.map((u) => `
    <label class="li">
      <input type="checkbox" data-a="pick" data-id="${esc(i.id)}" data-e="${esc(u.entity_id)}" ${unpicked.has(u.entity_id) ? "" : "checked"} ${u.in_progress ? "disabled" : ""} aria-label="Select ${esc(u.title)}">
      <span class="avatar-ic ${u.kind === "core" || u.kind === "os" ? "blue" : ""}">${ic(iconFor[u.kind] || "puzzle")}</span>
      <div class="txt"><div class="t1">${esc(u.title)} ${esc(u.latest)}</div>
        <div class="t2">${esc(kindLabel[u.kind] || "")} · installed ${esc(u.installed || "?")}${u.kind === "os" ? " · reboots" : ""}${u.in_progress ? " · <b>installing…</b>" : ""}${notes(u)}</div></div>
    </label>`).join("");
  const n = here.filter((u) => !u.in_progress && !unpicked.has(u.entity_id)).length;
  const mayUpdate = can(i, "update");
  let block = "";
  if (there.length) {
    const devices = [];
    for (const u of there) if (u.device_url && /^https?:\/\//i.test(u.device_url) && !devices.some((d) => d.url === u.device_url)) devices.push({ url: u.device_url, name: u.device_name || "device" });
    block = `<div class="sechead">Install on the device itself (${there.length})</div>${there.map((u) => `
      <div class="li"><span class="avatar-ic">${ic(iconFor[u.kind] || "puzzle")}</span>
        <div class="txt"><div class="t1">${esc(u.title)} ${esc(u.latest)}</div>
          <div class="t2">installed ${esc(u.installed || "?")}${u.device_name ? ` · ${esc(u.device_name)}` : ""}${notes(u)}</div></div></div>`).join("")}
      <div class="card-actions"><span class="muted">${devices.length ? "" : "Home Assistant cannot install these. Install them on the device or service itself."}</span><div class="right">
        ${mayUpdate ? `<button class="btn plain" data-a="skip" data-id="${esc(i.id)}" ${i.online ? "" : "disabled"}>Skip ${there.length === 1 ? "this" : "these"}</button>` : ""}
        ${devices.slice(0, 3).map((d) => `<a class="btn plain" href="${esc(d.url)}" target="_blank" rel="noopener">${ic("open", "xs")}Open ${esc(d.name)}</a>`).join("")}
      </div></div>`;
  }
  let head = items;
  if (here.length && !mayUpdate) {
    head = items.replace(/<input type="checkbox"[^>]*>/g, "") + `<div class="card-actions"><span class="muted">You can see these updates but not install them. Ask ${isCustomer() ? "your IT team" : "an admin"} for update rights.</span></div>`;
  } else if (here.length) {
    head = items + `
    <div class="card-actions">
      <div class="switch-row"><button class="switch" role="switch" aria-checked="${S.backupFirst}" aria-label="Back up first" data-a="backup-toggle"></button><span>Back up first</span></div>
      <div class="right"><button class="btn filled" data-a="install" data-id="${esc(i.id)}" ${n && i.online && !i.not_running && !i.updating && !i.restarting && !backupRunning(i) ? "" : "disabled"}>${i.updating ? "Updating…" : `${ic("up", "s")}Install ${plural(n, "update")}`}</button></div>
    </div>`;
  }
  if (!onPage) return `<section class="card wide"><h2>${title}</h2>${head}${block}</section>`;
  const count = st.updates.length;
  const [ready, about] = i.updating ? ["Installing updates…", "Home Assistant may restart while it does. You can leave this page; it goes on by itself."]
    : [here.length ? `${plural(count, "update")} ${count === 1 ? "is" : "are"} ready` : `${plural(count, "update")} to install on the device`,
      i.online ? "The home is working normally. Pick a quiet moment if it has to restart." : "They can be installed when the home is back online."];
  return `<section class="card wide ring"><div class="ready-head">${house({ level: i.updating ? "busy" : "info", icon: "up" }, 60)}<div><h2>${ready}</h2>
    <p>${about}</p></div></div>${head}${block}</section>`;
}

// problems counts open repairs plus integrations that failed to set up.
function problems(i) {
  const st = i.status;
  return st ? st.issues.length + (st.failed_entries || []).length : 0;
}

const ENTRY_STATE = { setup_retry: "Retrying setup", setup_error: "Setup failed", migration_error: "Migration failed", failed_unload: "Failed to unload" };

function repairsCard(i, titlePrefix) {
  const st = i.status;
  const title = `${titlePrefix ? esc(i.name) + " · " : ""}Repairs`;
  if (!st) return `<section class="card"><h2>${title}</h2><div class="empty">No data yet.</div></section>`;
  if (!problems(i)) return `<section class="card"><h2>${title}</h2><div class="li short"><span class="avatar-ic blue">${ic("ok")}</span><div class="txt"><div class="t1">No repairs</div></div></div></section>`;
  const logNote = (l) => (l && l.length ? ` · ${l.length} log line${l.length === 1 ? "" : "s"}` : "");
  const row = (kind, n, icon, t1, t2) => `
    <button type="button" class="li click" data-a="repair" data-id="${esc(i.id)}" data-k="${kind}" data-n="${n}" aria-haspopup="dialog">
      <span class="avatar-ic red">${ic(icon)}</span>
      <span class="txt"><span class="t1">${esc(t1)}</span><span class="t2">${t2}</span></span>
      <span class="chev">${ic("chevron")}</span></button>`;
  const failed = (st.failed_entries || []).map((e, n) => row("entry", n, "puzzle", `${e.title || e.domain} is not working`,
    `${esc(e.domain)} · ${esc(ENTRY_STATE[e.state] || e.state)}${logNote(e.logs)}`)).join("");
  const issues = st.issues.map((is, n) => row("issue", n, "alert", is.title, `${esc(is.domain)}${is.severity ? " · " + esc(is.severity) : ""}${logNote(is.logs)}`)).join("");
  return `<section class="card"><h2>${title}</h2>${failed}${issues}
    <div class="card-actions"><span class="muted">${isCustomer() ? "Tap a repair to read more. Your IT team can see these too." : "Tap a repair to see what Home Assistant logged."}</span></div></section>`;
}

// repairDialog shows one repair: what is wrong, the warnings and errors Home
// Assistant logged for the integration, and links to fix it there.
function repairDialog(i, kind, n) {
  const st = i.status;
  if (!st) return;
  const p = kind === "entry" ? (st.failed_entries || [])[n] : st.issues[n];
  if (!p) return;
  const isEntry = kind === "entry";
  const title = isEntry ? `${p.title || p.domain} is not working` : p.title;
  const sub = isEntry ? `${p.domain} · ${ENTRY_STATE[p.state] || p.state}` : `${p.domain}${p.severity ? " · " + p.severity : ""}`;
  const text = isEntry ? p.reason || "" : p.description || "";
  const logs = p.logs || [];
  const base = haURL(i);
  const fixURL = base ? base + (isEntry ? `/config/integrations/integration/${encodeURIComponent(p.domain)}` : "/config/repairs") : "";
  const logsURL = base ? `${base}/config/logs?filter=${encodeURIComponent(p.domain)}` : "";
  const when = (l) => `${esc(ago(l.time))}${l.count > 1 ? ` · ${l.count}×` : ""}`;
  let logHtml;
  if (logs.length) {
    logHtml = `<div class="logs">${logs.map((l) => `
      <div class="log"><div class="lh"><span class="lvl ${/^warn/i.test(l.level) ? "w" : ""}">${esc(l.level)}</span>${when(l)}</div>
        <div class="msg">${esc(l.message)}</div>
        ${l.source ? `<div class="src">${esc(l.source)}</div>` : ""}
        ${l.exception ? `<details><summary>Traceback</summary><pre class="msg">${esc(l.exception)}</pre></details>` : ""}</div>`).join("")}</div>`;
  } else if (st.logs_read) {
    logHtml = `<p class="muted">Home Assistant logged no warnings or errors for ${esc(p.domain)} since it last started.</p>`;
  } else {
    logHtml = `<p class="muted">Update the HassFleet Connector on this home to 0.7.0 to see the log lines here.</p>`;
  }
  const d = openDialog(esc(title), `
    <div class="t2 muted">${esc(sub)}</div>
    ${text ? `<p class="desc">${esc(text)}</p>` : ""}
    ${!isEntry && p.learn_more_url && /^https:\/\//.test(p.learn_more_url) ? `<p style="margin:4px 0 0"><a href="${esc(p.learn_more_url)}" target="_blank" rel="noopener">Learn more</a></p>` : ""}
    ${isCustomer() && !logs.length ? "" : `<div class="sub">Logged by Home Assistant</div>${logHtml}`}
    ${base || isCustomer() ? "" : `<p class="muted">${can(i, "manage") ? `HassFleet does not know the address of this Home Assistant. <a href="#" data-r="addr">Set it</a> to open it from here.` : "HassFleet does not know the address of this Home Assistant."}</p>`}`,
    `<button class="btn plain left" data-r="copy">${ic("copy", "xs")}Copy</button>
     ${logsURL ? `<a class="btn plain" href="${esc(logsURL)}" target="_blank" rel="noopener">Logs</a>` : ""}
     ${fixURL ? `<a class="btn filled" href="${esc(fixURL)}" target="_blank" rel="noopener">${ic("open", "xs")}Open in Home Assistant</a>` : ""}`);
  d.el.addEventListener("click", (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r === "copy") {
      const lines = [`${i.name}: ${title}`, sub, text].filter(Boolean);
      for (const l of logs) {
        lines.push("", `${l.level} ${new Date(l.time).toLocaleString()}${l.count > 1 ? ` (${l.count}×)` : ""} ${l.logger}${l.source ? ` (${l.source})` : ""}`, l.message);
        if (l.exception) lines.push(l.exception);
      }
      copyText(lines.join("\n"));
      return;
    }
    if (b.dataset.r === "addr") { e.preventDefault(); closeDialog(); addressDialog(i); return; }
    closeDialog();
  });
}

// ---- instance page -------------------------------------------------------------------

function gb(n) { return n >= 100 ? `${Math.round(n)} GB` : `${(+n).toFixed(1)} GB`; }

// statusWord is the connection in a chip next to a home's name.
function statusWord(i) {
  if (waiting(i)) return ["wait", "Waiting for connector"];
  if (i.restarting) return ["busy", i.restarting.queued ? "Waiting to restart" : "Restarting"];
  if (i.backing_up && i.online) return ["busy", i.backing_up.queued ? "Waiting to back up" : "Backing up"];
  if (!i.online) return ["bad", "Offline"];
  if (i.last_error) return ["bad", "Error"];
  if (i.updating) return ["busy", "Updating"];
  if (i.not_running) return ["busy", "Not running yet"];
  return ["ok", "Online"];
}

// subline says what a home runs on.
function subline(i) {
  const st = i.status;
  if (!st) return MODE_LABEL[i.mode] || "";
  const t = st.install_type === "Home Assistant OS" ? "Home Assistant OS" : `Home Assistant ${st.install_type}`;
  return st.machine ? `${t} · ${st.machine}` : t;
}

function instancePage() {
  const i = S.instances.find((x) => x.id === S.detailId);
  if (!i) return `<div class="page narrow"><div class="card"><div class="empty">This home no longer exists. <a href="#/fleet">Back to the overview</a></div></div></div>`;
  const st = i.status;
  const read = st && !st.not_running;
  const ups = read ? st.updates.length : null, reps = st ? problems(i) : null;
  let backup = "–";
  if (read && st.backup.available) backup = st.backup.last_backup ? ago(st.backup.last_backup) : "None";
  else if (read) backup = "Not available";
  const group = S.groups.find((g) => g.id === i.group);
  const staff = !isCustomer();
  const crumbs = !staff ? `<a href="#/fleet">My homes</a>` : group ? `<a href="#/customers">Customers</a> / <a href="#/customers/${encodeURIComponent(group.id)}">${esc(group.name)}</a>` : `<a href="#/fleet">Overview</a>`;
  const sub = [staff && group ? group.name : "", st ? `Checked ${whenText(st.checked_at)}` : "Not checked yet", subline(i),
    i.access !== "manage" && staff ? `you can ${i.access === "update" ? "view and update" : "view"}` : ""].filter(Boolean).join(" · ");
  const [level, label] = statusWord(i);
  const note = openNote(i);
  const fact = (k, v) => `<div class="fact"><span class="fk">${k}</span><div>${v}</div></div>`;
  const h = healthSummary(i);
  const facts = `<section class="card"><div class="facts">
      ${fact("Version", st ? esc(st.version) : "–")}
      ${fact("Updates", ups === null ? "–" : ups ? `<span class="lv-info">${ups} available</span>` : "Up to date")}
      ${fact("Repairs", reps === null ? "–" : reps ? `<span class="err-text">${reps}</span>` : "None")}
      ${fact("Health", !h ? "–" : h.level === "ok" ? "Good" : `<span class="${h.level === "bad" ? "err-text" : "warn-text"}">${esc(h.text)}</span>`)}
      ${fact("Last backup", `<span class="${i.backup_overdue ? "err-text" : ""}">${esc(backup)}</span>`)}
    </div></section>`;
  const sec = (id, card) => card ? `<div id="sec-${id}">${card}</div>` : "";
  const jumps = [["updates", `Updates${ups ? ` (${ups})` : ""}`], ["repairs", `Repairs${reps ? ` (${reps})` : ""}`], ["backups", "Backups"], ["health", "Health"], ["history", "History"], staff ? ["connection", "Connection"] : null].filter(Boolean);
  return `<div class="page">
    <p class="crumbs">${crumbs} / ${esc(i.name)}</p>
    <div class="phead"><div><div class="title-row"><h1>${esc(i.name)}</h1><span class="chip ${level}">${level === "ok" ? ic("check", "xs") : ""}${label}</span></div><p class="eyebrow" style="margin:8px 0 0">${esc(sub)}</p></div>
      <div class="actions">
        ${can(i, "update") ? `<button class="btn plain" data-a="refresh" data-id="${esc(i.id)}">Check now</button>` : ""}
        ${can(i, "update") && staff ? `<button class="btn outlined" data-a="restart" data-id="${esc(i.id)}" ${canRestartNow(i) ? "" : "disabled"}>${ic("restart", "s")}Restart…</button>` : ""}
        ${can(i, "update") && st && st.backup.available ? `<button class="btn outlined" data-a="backup" data-id="${esc(i.id)}" ${canBackupNow(i) ? "" : "disabled"}>${ic("backup", "s")}Back up now…</button>` : ""}
        ${openButton(i, "filled")}
        ${menuBtn(i)}
      </div></div>
    ${note ? `<p class="open-note">${note}</p>` : ""}
    <nav class="jumps" aria-label="Sections of this home">${jumps.map(([id, l]) => `<button type="button" data-a="jump" data-to="${id}">${l}</button>`).join("")}</nav>
    ${restartBanner(i)}${notRunningBanner(i)}${backupBanner(i)}
    ${i.last_error ? `<div class="banner bad">${ic("alert")}<span class="grow">${esc(i.last_error)}</span></div>` : ""}
    ${st && st.warnings && st.warnings.length ? `<div class="banner">${ic("info")}<span class="grow">${esc(st.warnings.join(" "))}</span></div>` : ""}
    ${waiting(i) ? `<div class="banner info">${ic("info")}<span class="grow">${staff ? `<b>${esc(i.name)} has not connected yet.</b> Paste its connection key into the connector.` : `Your IT team is still setting ${esc(i.name)} up.`}</span>${staff && can(i, "manage") ? `<button class="btn outlined" data-a="rekey" data-id="${esc(i.id)}">New connection key</button>` : ""}</div>` : ""}
    ${!i.online && staff && !waiting(i) ? `<div class="banner bad">${ic("offline")}<span class="grow"><b>${esc(i.name)} is offline.</b> Check that the machine has power and internet${i.mode === "direct" ? " and that its address still answers" : " and that the connector is running"}. What you see below was read earlier.</span></div>` : ""}
    ${facts}
    <div class="detail">
      <div class="stack">
        ${sec("updates", updatesCard(i))}
        ${sec("repairs", repairsCard(i))}
        ${sec("trends", i.status || i.online ? trendsCard(i) : "")}
        ${sec("history", instanceActivityCard(i))}
        ${sec("log", staff ? logCard(i) : "")}
      </div>
      <div class="stack">
        ${sec("backups", backupsCard(i))}
        ${sec("health", healthCard(i))}
        ${sec("open", staff ? openCard(i) : "")}
        ${sec("system", systemCard(i))}
        ${sec("connection", staff ? connectionCard(i) : "")}
      </div>
    </div></div>`;
}

// ---- trends -------------------------------------------------------------------------

const TREND_RANGES = [["7d", "7 days", 7], ["30d", "30 days", 30], ["1y", "1 year", 365]];
const DAY = 86400;
const DOWN_DAY = 300; // seconds offline before a day counts as one with an outage; a restart is shorter

function trendRange() {
  let r = null;
  try { r = localStorage.getItem("hf-trend"); } catch (_) { /* not saved */ }
  return TREND_RANGES.find((x) => x[0] === r) || TREND_RANGES[1];
}

async function loadHistory(id, poll = false) {
  const range = trendRange()[0], key = `${id} ${range}`, old = S.history;
  if (old && old.key === key && old.data && Date.now() - old.at < 60000) return;
  try { S.history = { key, at: Date.now(), data: await api("GET", `/api/instances/${encodeURIComponent(id)}/history?range=${range}`, undefined, poll) }; }
  catch (err) { if (!old || old.key !== key) S.history = { key, at: Date.now(), error: err.message }; }
}

const dayShort = (d) => d.toLocaleDateString("en-GB", { day: "numeric", month: "short" });
const dayLong = (d) => d.toLocaleDateString("en-GB", { weekday: "short", day: "numeric", month: "short", year: "numeric" });
const dayOf = (s) => new Date(s + "T12:00:00");
const aboutDays = (n) => n <= 1 ? "a day" : n < 14 ? `${n} days` : `${Math.floor((n + 3) / 7)} weeks`;
const onlinePct = (up, down) => up + down === 0 ? "–" : down === 0 ? "100%" : `${(Math.floor(up / (up + down) * 1000) / 10).toFixed(1)}%`;
function hoursText(sec) {
  const m = Math.max(1, Math.round(sec / 60));
  if (m < 60) return `${m} min`;
  if (m < 2880) return `${Math.floor(m / 60)} h${m % 60 ? ` ${m % 60} min` : ""}`;
  return `${Math.floor(m / 1440)} days`;
}
const barName = (b) => b.from === b.to ? dayLong(dayOf(b.from)) : `${dayShort(dayOf(b.from))} to ${dayShort(dayOf(b.to))}`;
const barState = (b) => b.up + b.down === 0 ? "none" : b.down >= DOWN_DAY ? "down" : "up";
const barText = (b) => b.up + b.down === 0 ? "Not measured" : b.down < 30 ? "Online" : `Offline ${hoursText(b.down)}`;

function trendsCard(i) {
  const range = trendRange();
  const h = S.history && S.history.key === `${i.id} ${range[0]}` ? S.history : null;
  const d = h && h.data;
  const seg = `<div class="seg" role="group" aria-label="Period">${TREND_RANGES.map(([k, l]) => `<button data-a="trend" data-range="${k}" aria-pressed="${k === range[0]}">${l}</button>`).join("")}</div>`;
  const card = (body, foot = "") => `<section class="card" id="trends"><div class="h2row"><h2>Trends</h2>${seg}</div>${body}${foot}</section>`;
  if (!d) return card(`<div class="empty">${h && h.error ? esc(h.error) : "Loading…"}</div>`);
  if (!d.since) return card(`<div class="empty">HassFleet measures from now on. The first numbers are here within a few minutes.</div>`);
  const last = (k) => { const p = d.points.filter((x) => x[k] != null); return p.length ? p[p.length - 1][k] : null; };
  const disk = last("disk"), mem = last("mem");
  const row = (name, val, plot) => `<div class="ct"><div class="ct-h"><b>${name}</b><span>${val}</span></div>${plot}</div>`;
  let body = "";
  if (S.trendTable) body = trendTable(d);
  else {
    const plot = (k, label) => `<div class="plot" data-plot="${k}" tabindex="0" role="img" aria-label="${esc(label)}"></div>`;
    if (disk !== null) {
      const f = d.forecast, pct = Math.round(disk);
      const soon = f ? `${f.limit === 100 ? "full" : `${f.limit}%`} in about ${aboutDays(f.days)}` : "";
      body += row("Disk", `${pct}%${soon ? ` · <span class="${f.days <= 14 ? "warn-text" : ""}">${soon}</span>` : ""}`, plot("disk", `Disk use over ${range[1]}, now ${pct}%${soon ? `, ${soon}` : ""}`));
    }
    if (mem !== null) {
      const lo = Math.round(d.mem_low), hi = Math.round(d.mem_high), pct = Math.round(mem);
      const usual = d.mem_low == null ? "" : lo === hi ? ` · usually ${lo}%` : ` · usually ${lo} to ${hi}%`;
      body += row("Memory", pct + "%" + usual, plot("mem", `Memory use over ${range[1]}, now ${pct}%${usual}`));
    }
    const kinds = new Set(d.online.map(barState));
    const per = range[2] > 31 ? "in a week" : "in a day";
    const legend = [["down", `Offline for 5 minutes or longer ${per}`], ["none", "Not measured"]].filter(([k]) => kinds.has(k)).map(([k, l]) => `<span><i class="b ${k}"></i>${l}</span>`).join("");
    const val = onlinePct(d.up, d.down) + (d.down >= 30 ? ` · offline ${hoursText(d.down)}` : "");
    body += row("Online", val, `<div class="plot bars" data-plot="online" ${d.online.length > 60 ? "data-many" : ""} tabindex="0" role="img" aria-label="${esc(`Online over ${range[1]}: ${val}`)}"></div>${legend ? `<div class="bar-legend">${legend}</div>` : ""}`);
  }
  const notes = [];
  if (d.since > d.from + DAY) notes.push(`Measured since ${dayShort(new Date(d.since * 1000))}`);
  if (disk === null && mem === null) notes.push("disk and memory are only known on Home Assistant OS and Supervised");
  const note = notes.join("; ");
  return card(body, `<div class="card-actions"><span class="muted">${esc(note.charAt(0).toUpperCase() + note.slice(1))}</span><div class="right"><button class="btn plain" data-a="trend-table" aria-pressed="${!!S.trendTable}">${S.trendTable ? "Show charts" : "Show as table"}</button></div></div>`);
}

function trendTable(d) {
  const pad = (n) => String(n).padStart(2, "0");
  const iso = (t) => { const x = new Date(t * 1000); return `${x.getFullYear()}-${pad(x.getMonth() + 1)}-${pad(x.getDate())}`; };
  const has = (k) => d.points.some((p) => p[k] != null);
  const cols = [["disk", "Disk", (l) => l[l.length - 1]], ["mem", "Memory", (l) => l.reduce((a, b) => a + b, 0) / l.length]].filter(([k]) => has(k));
  const rows = d.online.filter((b) => b.up + b.down > 0 || d.points.some((p) => iso(p.t) >= b.from && iso(p.t) <= b.to)).reverse().map((b) => {
    const pts = d.points.filter((p) => iso(p.t) >= b.from && iso(p.t) <= b.to);
    return `<tr><td class="nw">${esc(barName(b))}</td>${cols.map(([k, , f]) => { const l = pts.map((p) => p[k]).filter((v) => v != null); return `<td>${l.length ? `${Math.round(f(l))}%` : "–"}</td>`; }).join("")}<td>${onlinePct(b.up, b.down)}</td><td class="${b.down >= DOWN_DAY ? "err-text" : ""}">${b.down >= 30 ? hoursText(b.down) : "–"}</td></tr>`;
  }).join("");
  return `<div class="trend-table"><table class="dt"><thead><tr><th>${d.online[0].from === d.online[0].to ? "Day" : "Week"}</th>${cols.map((c) => `<th>${c[1]}</th>`).join("")}<th>Online</th><th>Offline</th></tr></thead><tbody>${rows}</tbody></table></div>`;
}

// drawTrends fills the charts, at the width they have on the page.
function drawTrends() {
  const d = S.history && S.history.data;
  if (d) document.querySelectorAll(".plot[data-plot]").forEach((el) => el.dataset.plot === "online" ? drawBars(el, d) : drawLine(el, el.dataset.plot, d));
}

function drawBars(el, d) {
  el.innerHTML = d.online.map((b) => `<i class="b ${barState(b)}"></i>`).join("") + `<div class="tip" hidden></div>`;
  const w = el.clientWidth / d.online.length;
  el.hits = d.online.map((b, n) => ({ x: (n + .5) * w, html: `<b>${barText(b)}</b><span>${barName(b)}</span>` }));
}

function drawLine(el, key, d) {
  const range = trendRange()[2], W = el.clientWidth, H = key === "disk" ? 164 : 116;
  const L = 40, R = 12, T = 10, B = 24;
  const pts = d.points.filter((p) => p[key] != null).map((p) => ({ t: p.t, v: p[key] }));
  if (!pts.length || W < 80) return;
  const f = key === "disk" ? d.forecast : null;
  const end = d.to + (f ? Math.min(f.days, range * .3) * DAY : 0);
  const X = (t) => L + (Math.max(t, d.from) - d.from) / (end - d.from) * (W - L - R);
  const Y = (v) => T + (100 - Math.min(100, v)) / 100 * (H - T - B);
  const n = (v) => v.toFixed(1);
  // A longer time without measurements is a gap in the line.
  const gap = range > 31 ? 4 * DAY : range > 7 ? 1.5 * DAY : DAY / 4;
  let path = "";
  pts.forEach((p, k) => { path += `${k && p.t - pts[k - 1].t <= gap ? "L" : "M"}${n(X(p.t))},${n(Y(p.v))}${pts[k + 1] && pts[k + 1].t - p.t <= gap ? "" : "h.01"}`; });
  const grid = [0, 50, 100].map((v) => `<line class="grid-line" x1="${L}" x2="${W - R}" y1="${n(Y(v))}" y2="${n(Y(v))}"/><text x="${L - 8}" y="${n(Y(v) + 4)}" text-anchor="end">${v}%</text>`).join("");
  let limit = "";
  if (key === "disk") {
    // The label is above the line, or below it where the disk is fuller.
    const y = Y(DISK_FULL), above = !pts.some((p) => X(p.t) < L + 90 && p.v > DISK_FULL - 2);
    limit = `<line class="limit" x1="${L}" x2="${W - R}" y1="${n(y)}" y2="${n(y)}"/><text class="limit-t" x="${L + 4}" y="${n(above ? y - 3 : y + 14)}">Alert at ${DISK_FULL}%</text>`;
  }
  const lastP = pts[pts.length - 1], now = d.to - lastP.t <= gap;
  let more = "";
  if (f && now) {
    const days = Math.min((end - lastP.t) / DAY, (f.limit - lastP.v) / f.slope);
    more = `<path class="fc" d="M${n(X(lastP.t))},${n(Y(lastP.v))}L${n(X(lastP.t + days * DAY))},${n(Y(lastP.v + days * f.slope))}"/>`;
  }
  const lab = (t) => dayShort(new Date(t * 1000));
  const mid = (d.from + d.to) / 2;
  el.innerHTML = `<svg width="${W}" height="${H}" viewBox="0 0 ${W} ${H}" aria-hidden="true">${grid}${limit}
    <text x="${L}" y="${H - 5}">${lab(d.from)}</text><text x="${n(X(mid))}" y="${H - 5}" text-anchor="middle">${lab(mid)}</text><text x="${n(X(d.to))}" y="${H - 5}" text-anchor="${end > d.to + range * .05 * DAY ? "middle" : "end"}">Today</text>
    ${more}<path class="ln" d="${path}"/>${now ? `<circle class="dot" cx="${n(X(lastP.t))}" cy="${n(Y(lastP.v))}" r="4"/>` : ""}
    <g class="hv" hidden><line y1="${T}" y2="${H - B}"/><circle class="dot" r="5"/></g></svg><div class="tip" hidden></div>`;
  const when = (t) => { const x = new Date(t * 1000); return range > 31 ? dayLong(x) : `${dayLong(x)}, ${x.toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" })}`; };
  el.hits = pts.map((p) => ({ x: X(p.t), y: Y(p.v), html: `<b>${p.v.toFixed(1)}%</b><span>${when(p.t)}</span>` }));
}

// showTip shows the value nearest to the pointer, or none for null.
function showTip(el, k) {
  const tip = $(".tip", el), hv = $(".hv", el), hit = k === null ? null : el.hits[k];
  el.hit = hit ? k : null;
  if (!tip) return;
  tip.hidden = !hit;
  el.classList.toggle("on", !!hit);
  el.querySelectorAll(".b").forEach((b, n) => b.classList.toggle("sel", n === el.hit));
  if (hv) hv.toggleAttribute("hidden", !hit);
  if (!hit) return;
  tip.innerHTML = hit.html;
  const w = tip.offsetWidth;
  tip.style.left = `${Math.max(0, Math.min(el.clientWidth - w, hit.x > el.clientWidth / 2 ? hit.x - w - 12 : hit.x + 12))}px`;
  if (hv) {
    $("line", hv).setAttribute("x1", hit.x); $("line", hv).setAttribute("x2", hit.x);
    $("circle", hv).setAttribute("cx", hit.x); $("circle", hv).setAttribute("cy", hit.y);
  }
}
const plotAt = (e) => e.target.closest ? e.target.closest(".plot") : null;
document.addEventListener("pointermove", (e) => {
  const el = plotAt(e);
  document.querySelectorAll(".plot.on").forEach((p) => { if (p !== el && p !== document.activeElement) showTip(p, null); });
  if (!el || !el.hits) return;
  const x = e.clientX - el.getBoundingClientRect().left;
  let best = 0;
  el.hits.forEach((h, k) => { if (Math.abs(h.x - x) < Math.abs(el.hits[best].x - x)) best = k; });
  showTip(el, best);
});
document.addEventListener("focusout", (e) => { const el = plotAt(e); if (el && el.hits) showTip(el, null); });
document.addEventListener("keydown", (e) => {
  const el = plotAt(e);
  if (!el || !el.hits) return;
  const top = el.hits.length - 1, cur = el.hit == null ? top + 1 : el.hit;
  const to = { ArrowLeft: Math.max(0, cur - 1), ArrowRight: Math.min(top, cur + 1), Home: 0, End: top, Escape: null }[e.key];
  if (to === undefined) return;
  e.preventDefault();
  showTip(el, to);
});
let resizeTimer = null;
window.addEventListener("resize", () => { clearTimeout(resizeTimer); resizeTimer = setTimeout(drawTrends, 100); });

function kvCard(title, rows, foot) {
  const body = rows.filter((r) => r && r[1] !== "" && r[1] != null).map(([k, v]) => `<div class="k">${k}</div><div>${v}</div>`).join("");
  return `<section class="card"><h2>${title}</h2>${body ? `<div class="kv">${body}</div>` : `<div class="empty">No data yet.</div>`}${foot || ""}</section>`;
}

function systemCard(i) {
  const st = i.status;
  if (!st) return kvCard("System", []);
  const h = st.host;
  const old = i.mode !== "direct" && !st.entities;
  return kvCard("System", [
    ["Home Assistant", esc(st.version)],
    ["Installation", esc(st.install_type)],
    ["Operating system", st.os_version ? `Home Assistant OS ${esc(st.os_version)}` : h && h.os ? esc(h.os) : ""],
    ["Supervisor", esc(st.supervisor_version || "")],
    ["Machine", esc(st.machine || "")],
    ["Host name", esc((h && h.hostname) || i.hostname || "")],
    ["Location", esc(st.location_name || "")],
    ["Time zone", esc(st.time_zone || "")],
    ["Integrations", st.integrations ? String(st.integrations) : ""],
    ["Entities", st.entities ? String(st.entities) : ""],
  ], old && !isCustomer() ? `<div class="card-actions"><span class="muted">Update the HassFleet Connector on this home to see more details.</span></div>` : "");
}

function connectionCard(i) {
  const st = i.status || {};
  const link = (u) => (u && /^https?:\/\//i.test(u) ? `<a href="${esc(u)}" target="_blank" rel="noopener" class="mono">${esc(u)}</a>` : "");
  return kvCard("Connection", [
    ["Type", esc(MODE_LABEL[i.mode] || i.mode)],
    ["Connector", esc(i.connector_version || "")],
    ["Connected", i.online && i.since ? esc(ago(i.since)) : i.online ? "Yes" : `<span class="err-text">No</span>${i.last_ok ? ` · last seen ${esc(ago(i.last_ok))}` : ""}`],
    ["Connects from", esc((i.remote || "").replace(/:\d+$/, ""))],
    ["URL", link(i.url)],
    ["Address you set", link(i.open_url)],
    ["External URL", link(st.external_url)],
    ["Home Assistant Cloud", link(st.remote_url)],
    ["Internal URL", link(st.internal_url)],
    ["Local network", link(st.local_url)],
    ["Home Assistant user", !st.user ? "" : !st.not_admin ? `${esc(st.user)} · administrator` :
      `${esc(st.user)} · <span class="err-text">not an administrator</span>, so HassFleet cannot read the repairs and logs. ${
      i.mode === "direct" ? `Make this user an administrator in Home Assistant (Settings › People)${can(i, "manage") ? `, or <a href="#" data-a="token" data-id="${esc(i.id)}">replace the token</a>` : ""}.`
      : "Make this user an administrator in Home Assistant (Settings › People), or put an administrator's long-lived token in <span class=\"mono\">HA_TOKEN</span> and restart the connector."}`],
    ["Last checked", st.checked_at ? esc(ago(st.checked_at)) : "Never"],
    ["Problem", i.last_error ? `<span class="err-text">${esc(i.last_error)}</span>` : ""],
    ["Note", st.warnings && st.warnings.length ? esc(st.warnings.join(" ")) : ""],
  ], can(i, "manage") ? `<div class="card-actions"><span></span><div class="right">
      ${i.mode !== "direct" ? `<button class="btn outlined" data-a="rekey" data-id="${esc(i.id)}">New connection key</button>` : `<button class="btn outlined" data-a="token" data-id="${esc(i.id)}">Address and token</button>`}
      <button class="btn plain" data-a="address" data-id="${esc(i.id)}">Home Assistant address</button>
      <button class="btn danger" data-a="remove-home" data-id="${esc(i.id)}">Remove home</button></div></div>` : "");
}

function instanceActivityCard(i) {
  // By ID only: the name may have been another instance's before.
  const list = S.events.filter((e) => e.instance_id === i.id).slice(0, 15);
  return `<section class="card"><h2>History</h2>${list.length ? list.map((e) => `
    <div class="li short"><span class="avatar-ic ${e.level === "info" ? "blue" : "red"}">${ic(e.level === "info" ? "history" : "alert")}</span>
      <div class="txt"><div>${esc(e.text)}</div><div class="t2">${esc(new Date(e.at).toLocaleString())}${e.user ? ` · ${esc(e.user)}` : ""}</div></div></div>`).join("") : `<div class="empty">Nothing yet.</div>`}
    <div class="card-actions"><span></span><div class="right"><a class="btn plain" href="#/activity">All activity</a></div></div></section>`;
}

// ---- other pages ------------------------------------------------------------------------

const pageHead = (title, lead, actions = "") => `<div class="phead"><div><h1>${title}</h1>${lead ? `<p class="lead">${lead}</p>` : ""}</div>${actions ? `<div class="actions">${actions}</div>` : ""}</div>`;
const checkAllBtn = () => S.instances.some((i) => can(i, "update")) ? `<button class="btn outlined" data-a="check-all">${ic("refresh", "s")}Check all now</button>` : "";

// homeCards shows one card per home, folded to a line each when there are many.
function homeCards(list, key, card, summary) {
  const q = filterText(key);
  const shown = list.filter((i) => matches(i, q));
  if (!shown.length) return noMatch(q);
  if (list.length <= 2) return shown.map((i) => card(i, true)).join("");
  return shown.map((i) => `<div class="card foldcard"><details class="fold" data-key="${key}:${esc(i.id)}" ${S.open.has(`${key}:${i.id}`) ? "open" : ""}>
      <summary>${house(homeState(i), 36)}<span class="txt">${esc(i.name)}<span>${esc([groupName(i.group), summary(i)].filter(Boolean).join(" · "))}</span></span><span class="chev">${ic("chevron")}</span></summary>
      ${card(i, false)}</details></div>`).join("");
}

function updatesPage() {
  const withUpdates = byState(S.instances.filter((i) => i.status && i.status.updates.length)).map((x) => x.i);
  const rest = S.instances.length - withUpdates.length;
  const lead = !withUpdates.length ? "Everything is up to date." :
    `${plural(withUpdates.length, "home")} ${withUpdates.length === 1 ? "has" : "have"} updates.${rest ? ` ${rest === 1 ? "One is" : `${rest} are`} up to date or not known.` : ""}`;
  return `<div class="page narrow">${pageHead("Updates", lead, checkAllBtn())}
    ${withUpdates.length > 5 ? filterBox("updates", "Search homes with updates") : ""}
    ${withUpdates.length ? homeCards(withUpdates, "updates", (i, title) => updatesCard(i, title), (i) => plural(i.status.updates.length, "update"))
      : `<div class="card"><div class="li short"><span class="avatar-ic blue">${ic("ok")}</span><div class="txt"><div class="t1">Everything is up to date</div><div class="t2">Across ${plural(S.instances.length, "home")}</div></div></div></div>`}</div>`;
}

function repairsPage() {
  const withIssues = byState(S.instances.filter((i) => i.status && problems(i))).map((x) => x.i);
  return `<div class="page narrow">${pageHead("Repairs", withIssues.length ? `${plural(withIssues.length, "home")} ${withIssues.length === 1 ? "has" : "have"} something to fix.` : "Nothing needs fixing right now.", checkAllBtn())}
    ${withIssues.length > 5 ? filterBox("repairs", "Search homes with repairs") : ""}
    ${withIssues.length ? homeCards(withIssues, "repairs", (i, title) => repairsCard(i, title), (i) => plural(problems(i), "repair"))
      : `<div class="card"><div class="li short"><span class="avatar-ic blue">${ic("ok")}</span><div class="txt"><div class="t1">No repairs</div></div></div></div>`}</div>`;
}

function eventRow(e, named) {
  const by = [new Date(e.at).toLocaleString(), e.user, !isCustomer() && e.ip].filter(Boolean).map(esc).join(" · ");
  return `<div class="li short"><span class="avatar-ic ${e.level === "info" ? "blue" : "red"}">${ic(e.level === "info" ? "history" : "alert")}</span>
    <div class="txt"><div>${named && e.instance ? `<b>${esc(e.instance)}</b> · ` : ""}${esc(e.text)}</div><div class="t2">${by}</div></div></div>`;
}

function activityPage() {
  const q = filterText("activity");
  const list = S.events.filter((e) => !q || [e.instance, e.text, e.user].join(" ").toLowerCase().includes(q));
  const max = S.showAll.activity ? list.length : 100;
  const title = isCustomer() ? "History" : "Activity";
  return `<div class="page narrow">${pageHead(title, isCustomer() ? "What happened to your homes." : "What happened, and who did it.")}
    ${S.events.length ? filterBox("activity", "Search by home or words") : ""}
    <div class="card">${list.length ? list.slice(0, max).map((e) => eventRow(e, true)).join("") : `<div class="empty">${q ? `Nothing matches "${esc(q)}".` : "Nothing has happened yet."}</div>`}</div>
    ${list.length > max ? `<div><button class="btn outlined" data-a="show-all" data-key="activity">Show all ${list.length}</button></div>` : ""}</div>`;
}

// ---- settings ---------------------------------------------------------------------------

// Settings sections, like Home Assistant's Settings page.
const SETTINGS = [
  { id: "people", icon: "account", color: "blue", title: "People", text: "Invite people and set their rights", admin: true },
  { id: "notifications", icon: "bell", color: "orange", title: "Notifications", text: "Alerts through Home Assistant or e-mail", admin: true },
  { id: "connectors", icon: "lan", color: "green", title: "Connectors", text: "Address connectors dial, checks, backup warning and opening Home Assistant", admin: true },
  { id: "sso", icon: "key", color: "green", title: "Single sign-on", text: "Sign in with Authentik or another provider", admin: true },
  { id: "backups", icon: "backup", color: "blue", title: "Backups", text: "Copies of backups, and HassFleet's own backup", admin: true },
  { id: "appearance", icon: "palette", color: "purple", title: "Appearance", text: "Light, dark or follow your system", customer: true },
  { id: "security", icon: "shield", color: "red", title: "Security", text: "Two-factor sign-in, passkeys, password and sessions", customer: true },
  { id: "about", icon: "info", color: "grey", title: "About", text: "Version, what's new and earlier versions" },
];
const settingsFor = () => SETTINGS.filter((x) => isCustomer() ? x.customer : !x.admin || isAdmin());

function settingsPage() {
  const s = S.settings;
  const sec = SETTINGS.find((x) => x.id === S.settingsTab);
  if (!sec) {
    const rows = settingsFor().map((x) => `
      <a class="li click setting-row" href="#/settings/${x.id}"><span class="avatar-ic tint-${x.color}">${ic(x.icon)}</span>
        <div class="txt"><div class="t1">${x.title}</div><div class="t2">${x.id === "about" ? `HassFleet ${esc(S.me.version)} · ` : ""}${x.text}</div></div>
        <span class="chev">${ic("chevron", "s")}</span></a>`).join("");
    return `<div class="page narrow">${pageHead("Settings", "")}<section class="card settings-list">${rows}</section></div>`;
  }
  let body;
  if (S.settingsTab === "people") body = usersPage();
  else if (S.settingsTab === "notifications") body = notifySettings();
  else if (S.settingsTab === "sso") body = ssoSettings();
  else if (S.settingsTab === "appearance") body = appearanceSettings();
  else if (S.settingsTab === "security") body = securitySettings();
  else if (S.settingsTab === "about") body = aboutPage();
  else if (!s) body = `<div class="card"><div class="empty">Loading…</div></div>`;
  else if (S.settingsTab === "connectors") body = connectorsSettings(s);
  else body = backupSettings(s);
  return `<div class="page narrow"><p class="crumbs"><a href="#/settings">Settings</a> / ${sec.title}</p>${pageHead(sec.title, "")}${body}</div>`;
}

function appearanceSettings() {
  const t = getTheme();
  return `<section class="card"><h2>Theme</h2><div class="card-content">
      <div class="theme-choices" role="radiogroup" aria-label="Theme">${["auto", "light", "dark"].map((v) => `
        <label><input type="radio" name="theme" value="${v}" ${t === v ? "checked" : ""}>${ic(THEME_ICON[v], "s")}${THEME_LABEL[v]}</label>`).join("")}</div>
      <p class="muted small" style="margin:12px 0 0">Saved in this browser.</p>
    </div></section>`;
}

// openChecklist is what it takes to open homes through HassFleet, and how far
// this HassFleet is with it.
function openChecklist(s) {
  const d = (s.open_domain || "ha.example.com").replace(/:\d+$/, "");
  const homes = S.instances.filter((i) => i.mode !== "direct");
  const allowed = homes.filter((i) => i.open && i.open.allowed).length, on = homes.filter((i) => i.open && i.open.on).length;
  const steps = [
    [!!s.open_domain, "Domain for homes", s.open_domain ? `Set to <span class="mono">${esc(s.open_domain)}</span>.` : "Enter it above."],
    [false, "Wildcard DNS", `A DNS record for <span class="mono">*.${esc(d)}</span> that points at your reverse proxy.`],
    [false, "Wildcard certificate", `A certificate for <span class="mono">*.${esc(d)}</span> in the reverse proxy.`],
    [false, "Proxy rule", `The proxy (for example Zoraxy) sends <span class="mono">*.${esc(d)}</span> to the address of this dashboard, with WebSockets and no limit on the size of uploads (backups are large).`],
    [allowed > 0, "Connector permission", `Turn on <b>Allow opening from HassFleet</b> in the connector of each home. ${allowed} of ${plural(homes.length, "home")} with a connector allow it.`],
    [on > 0, "Switch", `Switch it on on each home's page. ${on} switched on. For a customer's own people, also tick <b>Let their people open their homes</b> on the customer's page.`],
  ];
  return `<ul class="check-list">${steps.map(([done, t, text], n) => `<li><span class="mark ${done ? "done" : ""}">${done ? ic("check", "xs") : n + 1}</span><span><b>${t}</b><br><span class="small muted">${text}</span></span></li>`).join("")}</ul>
    ${s.open_domain ? `<p class="muted small" style="margin:0">Test opens an address under the domain and shows whether DNS, certificate and proxy lead here.</p>` : ""}`;
}

function connectorsSettings(s) {
  if (!isAdmin()) return "";
  return `<form class="card" id="set-form"><h2>Connectors</h2><div class="card-content">
      <div class="field"><label for="pa">Domain or IP address for connectors</label><input id="pa" value="${esc(s.public_address)}"><span class="hint">Where connectors dial in: https:// for your web proxy, or name:port for the connector port. Used in new connection keys.</span></div>
      <div class="field"><label for="ps">Check every (seconds)</label><input id="ps" type="number" min="30" max="3600" value="${esc(s.poll_seconds)}"></div>
      <div class="field"><label for="bd">Warn when the last backup is older than (days)</label><input id="bd" type="number" min="1" max="90" value="${esc(s.backup_days)}"></div>
      <p class="muted small">Certificate fingerprint: <span class="mono">${esc(s.fingerprint)}</span></p>
    </div><div class="card-actions"><span></span><div class="right"><button class="btn filled" type="submit">Save</button></div></div></form>
    <form class="card" id="od-form"><h2>Open Home Assistant</h2><div class="card-content">
      <p class="muted" style="margin-top:0">People can open a home's Home Assistant from HassFleet, also when that home cannot be reached from outside. Every home gets its own address, such as <span class="mono">julian.${esc(s.open_domain || "ha.example.com")}</span>.</p>
      <div class="field"><label for="od">Domain for homes</label><input id="od" value="${esc(s.open_domain || "")}" placeholder="ha.example.com" autocapitalize="off" spellcheck="false"><span class="hint">Empty means nobody can open a home through HassFleet.</span></div>
      ${openChecklist(s)}
    </div><div class="card-actions"><span></span><div class="right">${s.open_test ? `<a class="btn plain" href="${esc(s.open_test)}" target="_blank" rel="noopener noreferrer">Test</a>` : ""}<button class="btn filled" type="submit">Save</button></div></div></form>`;
}

function backupSettings(s) {
  if (!isAdmin()) return "";
  const on = S.instances.filter((i) => i.copy_backups);
  const used = s.disk_total ? Math.round(((s.disk_total - s.disk_free) / s.disk_total) * 100) : null;
  return `<form class="card" id="bk-form"><h2>Backups in HassFleet</h2><div class="card-content">
      <div class="field"><label for="kc">Copies to keep per home</label><input id="kc" type="number" min="1" max="50" value="${esc(s.keep_copies || 3)}"><span class="hint">When there are more, the oldest copy is removed; the newest automatic copy is always kept. Lowering it removes the oldest copies right away.</span></div>
    </div>
    <div class="kv">
      <div class="k">Stored</div><div>${s.copies ? `${s.copies} cop${s.copies === 1 ? "y" : "ies"} · ${sizeText(s.copies_size)}` : "No copies yet"}</div>
      ${used !== null ? `<div class="k">Free space</div><div>${sizeText(s.disk_free)} free on the disk of HassFleet<div class="meter ${used >= DISK_FULL ? "high" : ""}"><span style="width:${used}%"></span></div></div>` : ""}
      <div class="k">Copy automatically</div><div>${on.length ? on.slice(0, 8).map((i) => `<a href="#/instance/${encodeURIComponent(i.id)}">${esc(i.name)}</a>`).join(", ") + (on.length > 8 ? ` and ${on.length - 8} more` : "") : "None yet. Switch it on in the Backups card of a home."}</div>
    </div>
    <div class="card-actions"><span class="muted">A failed or damaged copy is sent as a backup notification</span><div class="right"><button class="btn filled" type="submit">Save</button></div></div></form>
    <form class="card" id="sb-form"><h2>HassFleet's own backup</h2>
    <div class="li short"><span class="avatar-ic blue">${ic("shield")}</span><div class="txt"><div class="t1">Homes, people, settings and keys</div><div class="t2">Without it, every connector needs a new key when this machine breaks.</div></div></div>
    <div class="kv">
      <div class="k">Last download</div><div>${s.self_backup_at ? esc(ago(s.self_backup_at)) : `<span class="warn-text">Never</span>`}</div>
      <div class="k">Not included</div><div>Backup copies${s.copies ? ` (${sizeText(s.copies_size)})` : ""}</div>
    </div>
    <div class="card-content">
      <div class="field"><label for="sbp">Password for the backup</label><input id="sbp" type="password" autocomplete="new-password" minlength="10" maxlength="200" required><span class="hint">At least 10 characters. Without this password the backup cannot be opened.</span></div>
      <div class="field"><label for="sbp2">Repeat password</label><input id="sbp2" type="password" autocomplete="new-password" maxlength="200" required></div>
    </div>
    <div class="card-actions"><span class="muted">Restore it in the setup of a new HassFleet</span><div class="right"><button class="btn filled" type="submit">${ic("download", "xs")}Download</button></div></div></form>`;
}

// ---- single sign-on ----------------------------------------------------------------------

const ssoLabel = () => (S.me && S.me.sso && S.me.sso.label) || "single sign-on";
// SSO_ERRORS words the codes of /?sso_error=. The code itself is never shown.
const SSO_ERRORS = {
  off: () => "Single sign-on is switched off.",
  provider: () => "The sign-in provider did not answer as expected. Try again, or sign in with your password.",
  state: () => "That sign-in took too long or was already used. Try again.",
  denied: () => "Your account is not in a group that may use HassFleet. Ask your IT team.",
  name_taken: () => `A HassFleet account with your username already exists. Sign in with your password, then connect ${ssoLabel()} under Security.`,
  linked_elsewhere: () => `That ${ssoLabel()} account is already connected to another HassFleet account.`,
  no_auth_time: () => `${sentence(ssoLabel())} did not say when you signed in, so HassFleet cannot confirm it's you. Ask your IT team: an admin with a password can do this.`,
};

// goSSO leaves for the provider. It comes back to the page it left.
function goSSO(url, hash, purpose) {
  try { sessionStorage.setItem("hf-after-sso", JSON.stringify({ hash, purpose })); } catch (_) { /* ends up on the overview */ }
  location.assign(url);
}

// confirmWithSSO asks to sign in again, for a step that accounts without a
// password confirm that way. The address is HassFleet's own or nothing.
function confirmWithSSO(url) {
  if (!String(url).startsWith("/api/sso/start?")) return;
  const d = openDialog("Confirm it's you", `<p style="margin-top:0">Sign in with ${esc(ssoLabel())} once more, then do this again. It counts for 5 minutes.</p>`,
    `<button class="btn plain" data-r="0">Cancel</button><button class="btn filled" data-r="1">Sign in with ${esc(ssoLabel())}</button>`);
  d.el.addEventListener("click", (e) => {
    const b = e.target.closest("[data-r],[data-close]");
    if (!b) return;
    if (b.dataset.r === "1") return goSSO(url, location.hash, "confirm");
    closeDialog();
  });
}

// ssoResult reads what the provider's way back left behind, once.
function ssoResult() {
  const code = new URLSearchParams(location.search).get("sso_error");
  let back = null;
  try { back = JSON.parse(sessionStorage.getItem("hf-after-sso") || "null"); sessionStorage.removeItem("hf-after-sso"); } catch (_) { /* none */ }
  if (back && !String(back.hash).startsWith("#/")) back.hash = "";
  if (code !== null || back) history.replaceState(null, "", location.pathname + ((back && back.hash) || location.hash));
  const error = code === null ? "" : Object.hasOwn(SSO_ERRORS, code) ? SSO_ERRORS[code]() : "Single sign-on did not work.";
  return { error, purpose: back && back.purpose };
}

async function loadSSO() {
  S.ssoDraft = null;
  S.ssoTest = null;
  S.sso = await api("GET", "/api/settings/sso").catch((err) => ({ error: err.message }));
}

// readSSOForm keeps what was typed, so a refresh does not lose it.
function readSSOForm() {
  const f = $("#sso-form");
  if (!f) return S.ssoDraft;
  const v = (id) => $("#" + id, f).value.trim();
  const d = { enabled: $("#so-on", f).checked, label: v("so-label"), issuer: v("so-issuer"), client_id: v("so-id"), client_secret: $("#so-secret", f).value,
    base_url: v("so-base"), admin_group: v("so-admin"), groups_claim: v("so-claim") };
  if ($("#so-scopes", f)) d.extra_scopes = v("so-scopes");
  return (S.ssoDraft = d);
}

const callbackURL = (base) => base ? base.replace(/\/+$/, "") + "/api/sso/callback" : "";

function ssoSettings() {
  if (!isAdmin()) return "";
  const s = S.sso;
  if (!s) return `<div class="card"><div class="empty">Loading…</div></div>`;
  if (s.error) return `<div class="card"><div class="empty">${esc(s.error)}</div></div>`;
  const d = S.ssoDraft || { ...s, base_url: s.base_url || location.origin, client_secret: "" };
  const cb = callbackURL(d.base_url) || s.callback_url || "";
  const t = S.ssoTest;
  const field = (id, label, value, hint, extra = "") => `<div class="field"><label for="${id}">${label}</label><input id="${id}" value="${esc(value || "")}" spellcheck="false" autocomplete="off" autocapitalize="off" ${extra}>${hint ? `<span class="hint">${hint}</span>` : ""}</div>`;
  const scopes = s.extra_scopes === undefined ? "" : field("so-scopes", "Extra scopes", Array.isArray(d.extra_scopes) ? d.extra_scopes.join(" ") : d.extra_scopes, "openid, profile and email are always asked for.");
  const withGroup = S.groups.filter((g) => g.sso_group);
  return `<form class="card" id="sso-form" autocomplete="off" novalidate><h2>Provider</h2><div class="card-content">
      <label class="check"><input type="checkbox" id="so-on" ${d.enabled ? "checked" : ""}>Let people sign in with this provider</label>
      <p class="muted small" style="margin:0 0 16px">Signing in with a HassFleet password keeps working, so you can always get in when the provider is down.</p>
      ${field("so-base", "Address of HassFleet", d.base_url, "The address people open HassFleet at.", `type="url" placeholder="https://hassfleet.example.com"`)}
      <div class="field"><label for="so-cb">Callback URL (redirect URI)</label><div class="copybox" style="margin:0"><span class="mono" id="so-cb">${esc(cb)}</span><button type="button" class="icon-btn" data-a="copy-callback" aria-label="Copy the callback URL">${ic("copy", "s")}</button></div><span class="hint">Enter exactly this at the provider.</span></div>
      ${field("so-label", "Name on the sign-in button", d.label, "", `maxlength="60" placeholder="Authentik"`)}
      ${field("so-issuer", "Issuer address", d.issuer, "In Authentik: the provider's OpenID Configuration Issuer.", `type="url" placeholder="https://auth.example.com/application/o/hassfleet/"`)}
      <div class="row2">
        <div class="grow">${field("so-id", "Client ID", d.client_id, "")}</div>
        <div class="grow"><div class="field"><label for="so-secret">Client secret</label><input id="so-secret" type="password" autocomplete="new-password" value="${esc(d.client_secret || "")}" placeholder="${s.has_secret ? "Saved; type to replace" : ""}"><span class="hint">Stored encrypted.</span></div></div>
      </div>
      <div class="row2">
        <div class="grow">${field("so-admin", "Admin group", d.admin_group, "Members become admins of HassFleet.")}</div>
        <div class="grow">${field("so-claim", "Groups claim", d.groups_claim, "Where the provider lists a person's groups.", `placeholder="groups"`)}</div>
      </div>
      ${scopes}
      ${t ? `<p class="${t.ok ? "form-ok" : "form-error"}" role="status">${t.ok ? "The provider answered. Signing in can work." : esc(t.problem || "The provider could not be reached.")}</p>` : ""}
    </div><div class="card-actions"><span></span><div class="right"><button class="btn outlined" type="button" data-a="sso-test">Test</button><button class="btn filled" type="submit">Save</button></div></div></form>
    <section class="card"><h2>Who gets in</h2><div class="card-content">
      <p class="muted" style="margin-top:0">People in the admin group become admins. People in a customer's group become that customer's people. Anyone else is turned away.</p>
      ${withGroup.length ? `<ul class="check-list">${withGroup.map((g) => `<li><span><a href="#/customers/${encodeURIComponent(g.id)}">${esc(g.name)}</a>: group <b>${esc(g.sso_group)}</b></span></li>`).join("")}</ul>` : `<p class="muted" style="margin:0">Set a group on a <a href="#/customers">customer's page</a>.</p>`}
    </div></section>
    <section class="card"><h2>Set up in Authentik</h2><div class="card-content">
      <ol class="steps">
        <li><div>Create a provider of the type <b>OAuth2/OpenID</b>, client type <b>Confidential</b>, with the callback URL above as redirect URI and the scopes openid, profile and email.</div></li>
        <li><div>Create an application for that provider, and give the right people access to it.</div></li>
        <li><div>Copy its issuer, client ID and client secret into the form, press Test, then Save.</div></li>
      </ol></div></section>`;
}

async function testSSO() {
  const d = readSSOForm();
  if (!d) return;
  S.ssoTest = null;
  try { S.ssoTest = await api("POST", "/api/settings/sso/test", { issuer: d.issuer }); }
  catch (err) { S.ssoTest = { ok: false, problem: err.message }; }
  renderPage();
}

async function saveSSO() {
  const d = readSSOForm();
  if (!d) return;
  const v = await stepUpDialog("Save single sign-on", "This decides who can sign in to HassFleet. Confirm it's you.", "Save");
  if (!v) return;
  const body = { ...d, password: v.password, code: v.code };
  if (d.extra_scopes !== undefined && Array.isArray(S.sso.extra_scopes)) body.extra_scopes = d.extra_scopes.split(/[\s,]+/).filter(Boolean);
  await api("PUT", "/api/settings/sso", body);
  await loadSSO();
  await loadMe();
  toast("Single sign-on saved");
}

// downloadSelfBackup asks who it is, then saves the encrypted file.
async function downloadSelfBackup(backupPassword) {
  const v = await stepUpDialog("Download HassFleet's own backup", "The file holds the keys to your homes, so confirm it's you.", "Download");
  if (!v) return false;
  const res = await fetch("/api/self-backup", {
    method: "POST", credentials: "same-origin", headers: { "X-HassFleet": "1", "Content-Type": "application/json" },
    body: JSON.stringify({ backup_password: backupPassword, password: v.password, code: v.code }),
  });
  if (!res.ok) {
    const out = (await res.json().catch(() => null)) || {};
    if (res.status === 403 && out.sso_confirm) confirmWithSSO(out.sso_confirm);
    throw new Error(sentence(out.error || `Request failed (${res.status})`));
  }
  const name = (/filename="([^"]+)"/.exec(res.headers.get("Content-Disposition") || "") || [])[1] || "hassfleet.hfbackup";
  const a = document.createElement("a");
  a.href = URL.createObjectURL(await res.blob());
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 60000);
  return true;
}

// ---- notifications ------------------------------------------------------------------

const NOTIFY_KINDS = [
  ["offline", "A home is offline", "After the minutes below, and again when it is back."],
  ["integration", "An integration fails to set up", "For example a cloud integration that cannot reach its service; and when it works again."],
  ["update_result", "An update is done or did not work", "What was updated, and what was not."],
  ["updates", "New updates are available", "Once per new version."],
  ["backup", "Backups", "The last backup is older than the backup warning under Connectors, or a backup or copy failed; and when a new one is made."],
  ["health", "A disk fills up or a battery runs low", "When a disk is 90% full or a battery drops to 20% or lower."],
  ["security", "Sign-in problems and account changes", "Failed sign-ins, new passkeys, password, people and rights."],
];

const WEEKDAYS = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];

function weeklyCard(n) {
  const w = n.weekly, saved = (S.notify || {}).weekly || {};
  if (!w) return "";
  const channel = n.ha_enabled || n.mail_enabled;
  const opts = (list, cur) => list.map(([v, l]) => `<option value="${v}" ${v === cur ? "selected" : ""}>${l}</option>`).join("");
  const next = saved.on && saved.next && channel ? new Date(saved.next) : null;
  return `<section class="card"><h2>Weekly summary</h2><div class="card-content">
      <label class="check nk"><input type="checkbox" id="nwk" ${w.on ? "checked" : ""}><span><span class="t1">Send a summary every week</span></span></label>
      <div class="nt-fields ${w.on ? "" : "off"}"><div class="row2">
        <div class="field grow"><label for="nwd">Day</label><select id="nwd" class="select">${opts([1, 2, 3, 4, 5, 6, 0].map((d) => [d, WEEKDAYS[d]]), w.day)}</select></div>
        <div class="field grow"><label for="nwh">Time</label><select id="nwh" class="select">${opts([...Array(24).keys()].map((h) => [h, `${String(h).padStart(2, "0")}:00`]), w.hour)}</select></div>
      </div></div>
      <p class="muted" style="margin:0">By e-mail you get the full table. Through Home Assistant you get a short version with only what needs you.</p>
      ${w.on && !channel ? `<p class="warn-text" style="margin:8px 0 0">Switch on Home Assistant or e-mail above, or it goes nowhere.</p>` : ""}
    </div><div class="card-actions"><span class="muted">${next ? `Next one ${WEEKDAYS[next.getDay()]} ${dayShort(next)}, ${next.toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" })}` : ""}</span><div class="right"><button class="btn plain" type="button" data-nt="weekly" ${channel ? "" : "disabled"}>Send now</button></div></div></section>`;
}

async function sendWeekly() {
  try {
    await saveNotify(true);
    toast("Sending the summary…");
    await api("POST", "/api/notify/weekly");
    toast("Summary sent");
  } catch (err) { toast(err.message); }
  S.notify = await api("GET", "/api/notify").catch(() => S.notify);
  renderPage();
}

async function loadNotify() {
  S.notify = await api("GET", "/api/notify").catch(() => null);
  S.notifyDraft = null;
  const n = S.notify;
  if (n && n.ha_instance && !(S.notifyServices || {})[n.ha_instance]) loadNotifyServices(n.ha_instance, false);
}

async function loadNotifyServices(id, rerender = true) {
  S.notifyServices = S.notifyServices || {};
  S.notifyServices[id] = { loading: true };
  if (rerender) renderPage();
  try { S.notifyServices[id] = { list: await api("GET", "/api/notify/services?instance=" + encodeURIComponent(id)) }; }
  catch (err) { S.notifyServices[id] = { error: err.message }; }
  if (route() === "settings" && S.settingsTab === "notifications") renderPage();
}

// readNotifyForm keeps what was typed, so a refresh does not lose it.
function readNotifyForm() {
  const f = $("#nt-form");
  if (!f) return S.notifyDraft || S.notify;
  const v = (id) => $("#" + id, f).value.trim();
  const kinds = {};
  NOTIFY_KINDS.forEach(([k]) => { kinds[k] = $("#nk-" + k, f).checked; });
  return {
    kinds, offline_minutes: +v("nom") || 5,
    ha_enabled: $("#nha", f).checked, ha_instance: v("nhi"), ha_service: v("nhs"),
    mail_enabled: $("#nml", f).checked, mail_host: v("nmh"), mail_port: +v("nmp") || 587, mail_security: v("nms"),
    mail_user: v("nmu"), mail_password: $("#nmw", f).value, has_password: (S.notify || {}).has_password,
    mail_from: v("nmf"), mail_to: v("nmt").split(/[,;\s]+/).filter(Boolean),
    last_error: (S.notify || {}).last_error, last_sent: (S.notify || {}).last_sent,
    weekly: $("#nwk", f) ? { on: $("#nwk", f).checked, day: +v("nwd"), hour: +v("nwh") } : undefined,
  };
}

function channelState(n, ch) {
  const err = (n.last_error || {})[ch], sent = (n.last_sent || {})[ch];
  if (err) return `<p class="err-text" style="margin:8px 0 0;font-size:14px">Last try failed: ${esc(err)}</p>`;
  if (sent) return `<p class="muted" style="margin:8px 0 0;font-size:14px">Last sent ${esc(ago(sent))}.</p>`;
  return "";
}

function notifySettings() {
  if (!isAdmin()) return "";
  const n = S.notifyDraft || S.notify;
  if (!n) return `<div class="card"><div class="empty">Loading…</div></div>`;
  const svc = (S.notifyServices || {})[n.ha_instance] || {};
  const insts = (S.instances || []).slice().sort(byName);
  let svcField;
  if (!n.ha_instance) svcField = `<select id="nhs" class="select" disabled><option value="">Choose a home first</option></select>`;
  else if (svc.loading) svcField = `<select id="nhs" class="select" disabled><option value="${esc(n.ha_service)}">Loading…</option></select>`;
  else if (svc.error) svcField = `<select id="nhs" class="select"><option value="${esc(n.ha_service)}">${esc(n.ha_service || "—")}</option></select><span class="hint err-text">${esc(svc.error)}</span>`;
  else {
    const list = svc.list || [];
    const opts = list.includes(n.ha_service) || !n.ha_service ? list : [n.ha_service, ...list];
    svcField = `<select id="nhs" class="select"><option value="">Choose…</option>${opts.map((s) => `<option value="${esc(s)}" ${s === n.ha_service ? "selected" : ""}>notify.${esc(s)}</option>`).join("")}</select>
      <span class="hint">mobile_app_… sends to a phone with the Companion app. persistent_notification shows it in Home Assistant itself.</span>`;
  }
  const chk = (id, on, label, hint = "") => `<label class="check nk"><input type="checkbox" id="${id}" ${on ? "checked" : ""}><span><span class="t1">${label}</span>${hint ? `<span class="t2">${hint}</span>` : ""}</span></label>`;
  return `<form id="nt-form" autocomplete="off">
    <section class="card"><h2>Notify me when</h2><div class="card-content">
      ${NOTIFY_KINDS.map(([k, l, h]) => chk("nk-" + k, n.kinds[k], l, h)).join("")}
      <div class="field" style="margin-top:12px"><label for="nom">Offline for at least (minutes)</label><input id="nom" type="number" min="1" max="1440" value="${esc(n.offline_minutes)}"><span class="hint">Short drops, such as a connector restarting for an update, are not sent.</span></div>
      <p class="muted small" style="margin:0">Alerts that follow each other within 20 seconds are sent as one message.</p>
      <p class="muted small" style="margin:8px 0 0">A customer's alert addresses, set on their page, get offline and backup alerts about their own homes. That needs e-mail below.</p>
    </div></section>

    <section class="card"><h2>Home Assistant</h2><div class="card-content">
      ${chk("nha", n.ha_enabled, "Send through Home Assistant", "Uses a notify service on one of your homes, for example your phone's Companion app.")}
      <div class="nt-fields ${n.ha_enabled ? "" : "off"}">
        <div class="field"><label for="nhi">Home</label><select id="nhi" class="select"><option value="">Choose…</option>${insts.map((i) => `<option value="${esc(i.id)}" ${i.id === n.ha_instance ? "selected" : ""}>${esc(i.name)}</option>`).join("")}</select>
          <span class="hint">Pick a home that is online most of the time. Needs connector 0.5.0 or later.</span></div>
        <div class="field"><label for="nhs">Notify service</label>${svcField}</div>
        ${channelState(n, "ha")}
      </div>
    </div><div class="card-actions"><span></span><div class="right"><button class="btn outlined" type="button" data-nt="test-ha" ${n.ha_enabled ? "" : "disabled"}>Send test</button></div></div></section>

    <section class="card"><h2>E-mail</h2><div class="card-content">
      ${chk("nml", n.mail_enabled, "Send by e-mail", "Through your own mail server (SMTP).")}
      <div class="nt-fields ${n.mail_enabled ? "" : "off"}">
        <div class="row2">
          <div class="field grow"><label for="nmh">Mail server</label><input id="nmh" value="${esc(n.mail_host)}" placeholder="smtp.example.com"></div>
          <div class="field port"><label for="nmp">Port</label><input id="nmp" type="number" min="1" max="65535" value="${esc(n.mail_port)}"></div>
        </div>
        <div class="field"><label for="nms">Encryption</label><select id="nms" class="select">
          ${[["starttls", "STARTTLS (usually port 587)"], ["tls", "TLS (usually port 465)"], ["none", "None (only for a server on this machine)"]].map(([v, l]) => `<option value="${v}" ${v === n.mail_security ? "selected" : ""}>${l}</option>`).join("")}</select></div>
        <div class="row2">
          <div class="field grow"><label for="nmu">Username</label><input id="nmu" value="${esc(n.mail_user)}" autocomplete="off"><span class="hint">Leave empty if the server needs no sign-in.</span></div>
          <div class="field grow"><label for="nmw">Password</label><input id="nmw" type="password" value="${esc(n.mail_password || "")}" autocomplete="new-password" placeholder="${n.has_password ? "Saved; type to replace" : ""}"><span class="hint">Stored encrypted.</span></div>
        </div>
        <div class="field"><label for="nmf">From</label><input id="nmf" value="${esc(n.mail_from)}" placeholder="HassFleet <fleet@example.com>"></div>
        <div class="field"><label for="nmt">To</label><input id="nmt" value="${esc((n.mail_to || []).join(", "))}" placeholder="you@example.com"><span class="hint">Separate more addresses with commas.</span></div>
        ${channelState(n, "mail")}
      </div>
    </div><div class="card-actions"><span></span><div class="right"><button class="btn outlined" type="button" data-nt="test-mail" ${n.mail_enabled ? "" : "disabled"}>Send test</button></div></div></section>

    ${weeklyCard(n)}

    <div class="form-end"><button class="btn filled" type="submit">Save</button></div>
  </form>`;
}

async function saveNotify(quiet = false) {
  const v = readNotifyForm();
  const body = { ...v };
  delete body.has_password; delete body.last_error; delete body.last_sent; delete body.weekly;
  await api("PUT", "/api/notify", body);
  // The time is in the time zone of this browser; the mail links to this address.
  if (v.weekly) await api("PUT", "/api/notify/weekly", { ...v.weekly, zone: Intl.DateTimeFormat().resolvedOptions().timeZone, url: location.origin });
  await loadNotify();
  if (!quiet) toast("Notifications saved");
}

async function testNotify(ch) {
  try {
    await saveNotify(true);
    toast("Sending a test…");
    await api("POST", "/api/notify/test", { channel: ch });
    toast(ch === "ha" ? "Test sent through Home Assistant" : "Test e-mail sent");
  } catch (err) { toast(err.message); }
  S.notify = await api("GET", "/api/notify").catch(() => S.notify);
  renderPage();
}

function securitySettings() {
  const sec = S.security;
  return `${securityCard()}
    ${ssoCard()}
    ${sec && !hasPassword() ? "" : `<form class="card" id="pw-form"><h2>Password</h2><div class="card-content">
      <input type="text" autocomplete="username" value="${esc(S.me.user.username)}" hidden>
      <div class="field"><label for="pc">Current password</label><input id="pc" type="password" autocomplete="current-password"></div>
      <div class="field"><label for="pk">Code from your authenticator app</label><input id="pk" inputmode="numeric" autocomplete="one-time-code" maxlength="9"><span class="hint">Or a recovery code.</span></div>
      <div class="field"><label for="pn">New password</label><input id="pn" type="password" autocomplete="new-password"><span class="hint">At least 10 characters. Other sessions are logged out${sec && sec.sso && sec.sso.linked ? ` and ${esc(ssoLabel())} is disconnected` : ""}.</span></div>
    </div><div class="card-actions"><span></span><div class="right"><button class="btn filled" type="submit">Change password</button></div></div></form>`}`;
}

// hasPassword: false for accounts that sign in through single sign-on only.
const hasPassword = () => !(S.security && S.security.sso && S.security.sso.has_password === false);

function ssoCard() {
  const x = S.security && S.security.sso;
  if (!x || !(x.available || x.linked || !hasPassword())) return "";
  const label = esc(x.label || ssoLabel());
  const text = !hasPassword() ? "Your account is managed there, with its own password and second step."
    : x.linked ? "You can sign in with it instead of your password." : "Sign in with it instead of your password. Your rights here stay as they are.";
  const button = !hasPassword() ? "" : x.linked ? `<button class="btn outlined" data-sec="sso-unlink">Disconnect ${label}</button>`
    : x.available ? `<button class="btn filled" data-sec="sso-link">Connect ${label}</button>` : "";
  return `<section class="card"><h2>Single sign-on</h2>
    <div class="li short"><span class="avatar-ic ${x.linked || !hasPassword() ? "blue" : ""}">${ic("key")}</span><div class="txt"><div class="t1">${!hasPassword() ? `You sign in with ${label}` : x.linked ? `Connected to ${label}` : `Not connected to ${label}`}</div><div class="t2">${text}</div></div></div>
    ${button ? `<div class="card-actions"><span></span><div class="right">${button}</div></div>` : ""}</section>`;
}

// ---- what's new and about --------------------------------------------------------------

const REPO = "https://github.com/TheTractorHacker/HassFleet";
const vparts = (v) => String(v).split(".").map((n) => parseInt(n, 10) || 0);
function vcmp(a, b) {
  const x = vparts(a), y = vparts(b);
  for (let i = 0; i < 3; i++) if ((x[i] || 0) !== (y[i] || 0)) return (x[i] || 0) - (y[i] || 0);
  return 0;
}
const known = (v) => RELEASES.some((r) => r.version === v);

function releaseBars(list, running, openFirst) {
  return list.map((r, n) => `<details class="release" ${openFirst && n === 0 ? "open" : ""}>
    <summary><span class="rel-v">v${esc(r.version)}</span>${r.version === running ? `<span class="tag">Running</span>` : ""}
      <span class="rel-n">${r.notes.length} change${r.notes.length === 1 ? "" : "s"}</span>${ic("chevron", "s rel-chev")}</summary>
    <ul>${r.notes.map((t) => `<li>${esc(t)}</li>`).join("")}</ul></details>`).join("");
}

// showWhatsNew opens the notes of versions this browser has not seen yet.
// A browser that never saw any gets only the running version's notes.
function showWhatsNew(all = false) {
  const running = S.me && S.me.version;
  if (!running || !known(running) || $("#dialog") || isCustomer()) return;
  const seen = localStorage.getItem("hf-seen-version");
  let list;
  if (all) list = RELEASES.slice(0, 6);
  else if (!seen) list = RELEASES.filter((r) => r.version === running);
  else list = RELEASES.filter((r) => vcmp(r.version, seen) > 0 && vcmp(r.version, running) <= 0);
  if (!list.length) return;
  const d = openDialog(`What's new in ${esc(list[0].version)}?`, `<div class="releases">${releaseBars(list, running, true)}</div>`,
    `<a class="btn plain" href="${REPO}/releases" target="_blank" rel="noopener">${ic("open", "xs")}All releases</a><button class="btn filled" data-x="ok">Close</button>`);
  d.el.querySelector(".dialog").classList.add("wide-dialog");
  const done = () => { localStorage.setItem("hf-seen-version", running); closeDialog(); };
  d.actions.querySelector("[data-x=ok]").onclick = done;
  d.el.querySelector("[data-close]").onclick = done;
}

function aboutPage() {
  const v = S.me.version;
  return `<section class="card"><div class="about-head"><img src="icon.svg" alt="" width="48" height="48">
      <div><div class="t1">HassFleet</div><div class="muted">Look after many Home Assistants from one place</div></div>
      <span class="tag big">${esc(v)}</span></div>
      <div class="card-actions"><span></span><div class="right">
        <button class="btn outlined" data-a="whats-new">${ic("star", "xs")}What's new</button>
        <a class="btn plain" href="${REPO}${known(v) ? `/releases/tag/v${encodeURIComponent(v)}` : "/releases"}" target="_blank" rel="noopener">${ic("open", "xs")}Release notes</a>
        <a class="btn plain" href="${REPO}/issues" target="_blank" rel="noopener">${ic("open", "xs")}Report a problem</a>
      </div></div></section>
    <section class="card"><h2>Versions</h2><div class="card-content releases">${releaseBars(RELEASES, v, false)}</div></section>`;
}

async function loadSettings() {
  S.settings = isCustomer() ? null : await api("GET", "/api/settings").catch(() => null);
  S.security = await api("GET", "/api/security").catch(() => null);
}

function securityCard() {
  const sec = S.security;
  if (!sec) return `<section class="card"><div class="empty">Loading…</div></section>`;
  const pk = sec.passkeys || [];
  const others = sec.sessions > 1 ? `<button class="btn plain" data-sec="others">Log out other sessions</button>` : "";
  if (!hasPassword()) return `<section class="card"><h2>Sessions</h2><div class="card-actions"><span class="muted">${sec.sessions} active session${sec.sessions === 1 ? "" : "s"}</span><div class="right">${others}</div></div></section>`;
  return `<section class="card"><h2>Two-step sign-in</h2>
    <div class="li short"><span class="avatar-ic blue">${ic("shield")}</span><div class="txt"><div class="t1">Two-factor sign-in is on</div>
      <div class="t2">${sec.recovery_left} of 10 recovery codes left${sec.recovery_left < 3 ? ` · <span class="err-text">make new ones</span>` : ""}</div></div></div>
    <div class="li short"><span class="avatar-ic">${ic("key")}</span><div class="txt"><div class="t1">Passkeys</div>
      <div class="t2">${passkeysAvailable() ? "Sign in with your fingerprint, face or device PIN. A passkey replaces password and code." : "Passkeys need HTTPS. Open HassFleet through its HTTPS address (for example via your reverse proxy) to add one."}</div></div></div>
    ${pk.map((p) => `<div class="li short sub"><div class="txt"><div class="t1">${esc(p.name)}</div><div class="t2">${esc(p.rp_id)} · added ${esc(new Date(p.created).toLocaleDateString())}${p.last_used ? ` · last used ${esc(ago(p.last_used))}` : " · never used"}</div></div>
      <button class="btn danger" data-sec="pk-del" data-id="${esc(p.id)}" data-name="${esc(p.name)}">Remove</button></div>`).join("")}
    <div class="card-actions"><span class="muted">${sec.sessions} active session${sec.sessions === 1 ? "" : "s"}</span><div class="right">
      ${others}
      <button class="btn plain" data-sec="recovery">New recovery codes</button>
      <button class="btn plain" data-sec="totp">Replace authenticator</button>
      ${passkeysAvailable() ? `<button class="btn filled" data-sec="pk-add">${ic("plus", "xs")}Add passkey</button>` : ""}
    </div></div></section>`;
}

// stepUpDialog asks for the password and a code again before a sensitive
// change. Resolves to {password, code, name} or null. An account without a
// password has nothing to type here. When it has to sign in again at the
// provider, nothing is asked: the server's refusal brings up confirmWithSSO.
// Once confirmed, it is only asked to go on.
async function stepUpDialog(title, text, okLabel, extra = "") {
  // Whether it is confirmed changes with time, so ask again for those.
  if (!S.security || !hasPassword()) S.security = await api("GET", "/api/security").catch(() => S.security);
  const pw = hasPassword();
  if (!pw && !extra && !(S.security.sso && S.security.sso.confirmed)) return { password: "", code: "", name: "" };
  return new Promise((resolve) => {
    const d = openDialog(title, `<p class="muted" style="margin-top:0">${text}</p>
      <form id="su-form">${extra}
        ${pw ? `<div class="field"><label for="sup">Password</label><input id="sup" type="password" autocomplete="current-password"></div>
        <div class="field"><label for="suc">Code from your authenticator app</label><input id="suc" inputmode="numeric" autocomplete="one-time-code" maxlength="9"><span class="hint">Or a recovery code.</span></div>` : ""}
        <button type="submit" hidden></button>
      </form>`,
      `<button class="btn plain" data-x="cancel">Cancel</button><button class="btn filled" data-x="ok">${okLabel}</button>`);
    (extra ? $("#suname") : pw ? $("#sup") : d.actions.querySelector("[data-x=ok]")).focus();
    const done = (v) => { closeDialog(); resolve(v); };
    const ok = () => done({ password: pw ? $("#sup").value : "", code: pw ? $("#suc").value.trim() : "", name: $("#suname") ? $("#suname").value.trim() : "" });
    d.actions.querySelector("[data-x=cancel]").onclick = () => done(null);
    d.actions.querySelector("[data-x=ok]").onclick = ok;
    $("#su-form").onsubmit = (e) => { e.preventDefault(); ok(); };
    d.el.querySelector("[data-close]").onclick = () => done(null);
  });
}

function showCodesDialog(title, text, codes) {
  const d = openDialog(title, `<p class="muted" style="margin-top:0">${text}</p>${recoveryBlock(codes)}`,
    `<span></span><button class="btn filled" data-x="done">Done</button>`);
  wireRecovery(d.el, codes);
  d.actions.querySelector("[data-x=done]").onclick = closeDialog;
}

async function securityAction(kind, el) {
  try {
    if (kind === "sso-link") {
      const v = await stepUpDialog(`Connect ${esc(ssoLabel())}`, "Who signs in there gets into this account. Confirm it's you.", "Continue");
      if (!v) return;
      await api("POST", "/api/sso/link", { password: v.password, code: v.code });
      return goSSO("/api/sso/start?purpose=link", "#/settings/security", "link");
    } else if (kind === "sso-unlink") {
      const v = await stepUpDialog(`Disconnect ${esc(ssoLabel())}?`, "You sign in with your password and authenticator app again. Your other sessions are logged out. Confirm it's you.", "Disconnect");
      if (!v) return;
      await api("DELETE", "/api/sso/link", { password: v.password, code: v.code });
      toast("Disconnected");
    } else if (kind === "others") {
      await api("POST", "/api/security/logout-others");
      toast("Other sessions logged out");
    } else if (kind === "recovery") {
      const v = await stepUpDialog("New recovery codes", "Your old recovery codes stop working.", "Make new codes");
      if (!v) return;
      const r = await api("POST", "/api/security/recovery", v);
      showCodesDialog("Your new recovery codes", "Each code works once. Store them somewhere safe.", r.recovery_codes);
    } else if (kind === "totp") {
      const v = await stepUpDialog("Replace authenticator", "You will scan a new QR code. The current app stops working once the new one is confirmed.", "Continue");
      if (!v) return;
      const t = await api("POST", "/api/2fa/begin", v);
      const d = openDialog("Scan the new QR code", `<div class="qr"><img src="${esc(t.qr)}" alt="QR code" width="180" height="180"></div>
        <p class="muted" style="font-size:14px">Key: <span class="mono">${esc(t.secret.replace(/(.{4})/g, "$1 ").trim())}</span></p>
        <div class="field"><label for="rtc">Code from the new app</label><input id="rtc" inputmode="numeric" autocomplete="one-time-code" maxlength="6"></div>`,
        `<button class="btn plain" data-x="cancel">Cancel</button><button class="btn filled" data-x="ok">Verify</button>`);
      $("#rtc").focus();
      d.actions.querySelector("[data-x=cancel]").onclick = closeDialog;
      await new Promise((resolve) => {
        d.actions.querySelector("[data-x=ok]").onclick = async () => {
          try {
            const r = await api("POST", "/api/2fa/confirm", { code: $("#rtc").value.trim() });
            closeDialog();
            showCodesDialog("Your new recovery codes", "The authenticator is replaced and other sessions are logged out. Your recovery codes are new too.", r.recovery_codes);
            resolve();
          } catch (err) { toast(err.message); }
        };
      });
    } else if (kind === "pk-add") {
      const v = await stepUpDialog("Add a passkey", "Confirm it's you, then follow your browser or phone.", "Continue",
        `<div class="field"><label for="suname">Name</label><input id="suname" placeholder="e.g. iPhone, YubiKey, Windows Hello" maxlength="60"></div>`);
      if (!v) return;
      const opts = await api("POST", "/api/passkeys/begin", { password: v.password, code: v.code });
      const cred = await navigator.credentials.create({ publicKey: creationOptions(opts.publicKey) });
      await api("POST", `/api/passkeys/finish?name=${encodeURIComponent(v.name || "Passkey")}`, attestationJSON(cred));
      toast("Passkey added");
    } else if (kind === "pk-del") {
      const v = await stepUpDialog(`Remove ${esc(el.dataset.name)}?`, "You can no longer sign in with this passkey.", "Remove");
      if (!v) return;
      await api("DELETE", `/api/passkeys/${encodeURIComponent(el.dataset.id)}`, v);
      toast("Passkey removed");
    }
  } catch (err) {
    toast(err.name === "NotAllowedError" ? "Cancelled" : err.message);
  }
  await loadSettings();
  renderPage();
}

// ---- rights helpers ------------------------------------------------------------------

const LEVELS = ["view", "update", "manage"];
const LEVEL_LABEL = { view: "View", update: "Update", manage: "Manage" };
const LEVEL_HINT = {
  view: "See status, updates, repairs and activity",
  update: "Also install updates and check now",
  manage: "Also rename, connection keys, remove, and add homes to the customer",
};
// LEVEL_TEXT is what a customer's person may do, in words.
const LEVEL_TEXT = { view: "Can view only", update: "Can view and update" };
const levelRank = (l) => LEVELS.indexOf(l) + 1;
const isAdmin = () => !!(S.me && S.me.user && S.me.user.role === "admin");
const isCustomer = () => !!(S.me && S.me.user && S.me.user.role === "customer");
const can = (i, l) => levelRank(i.access) >= levelRank(l);
const groupName = (id) => (S.groups.find((g) => g.id === id) || {}).name || "";
const canAdd = () => isAdmin() || S.groups.some((g) => g.access === "manage");
// customerOf is the customer and level of an account or invite.
function customerOf(x) {
  const g = (x.access || []).find((a) => a.group) || {};
  const c = x.customer;
  return { id: (c && c.id) || (typeof c === "string" && c) || g.group || "", level: x.level || g.level || "view" };
}

function accessSummary(x) {
  if (x.role === "admin") return "Admin · everything";
  const allGroups = S.allGroups || S.groups;
  const group = (id) => (allGroups.find((g) => g.id === id) || {}).name || "removed customer";
  if (x.role === "customer") { const c = customerOf(x); return `${group(c.id)} · ${LEVEL_TEXT[c.level] || ""}`; }
  if (!x.access || !x.access.length) return "No access yet";
  const instName = (id) => (S.instances.find((i) => i.id === id) || {}).name || "removed home";
  return x.access.map((g) => `${g.group ? group(g.group) : instName(g.instance)}: ${LEVEL_LABEL[g.level]}`).join(" · ");
}

// signInText says how an account gets in.
function signInText(x) {
  const parts = [];
  if (x.managed_by_sso) parts.push(`Signs in with ${esc(ssoLabel())}`);
  else {
    parts.push(x.two_factor ? "Two-factor on" : `<span class="err-text">Two-factor not set up yet</span>`);
    if (x.passkeys) parts.push(plural(x.passkeys, "passkey"));
    if (x.sso) parts.push(`${esc(ssoLabel())} connected`);
  }
  parts.push(x.last_login ? `last login ${esc(ago(x.last_login))}` : "never logged in");
  return parts.join(" · ");
}

// ---- users page ----------------------------------------------------------------------

async function loadUsers() {
  S.users = await api("GET", "/api/users").catch(() => null);
  S.allGroups = S.groups;
}

function usersPage() {
  const u = S.users;
  if (!u) return `<div class="card"><div class="empty">Loading…</div></div>`;
  const q = filterText("people");
  const found = u.users.filter((x) => !q || [x.username, accessSummary(x)].join(" ").toLowerCase().includes(q));
  const row = (x) => `
    <div class="li person"><span class="initials soft">${esc(initials(x.username))}</span>
      <div class="txt"><div class="t1">${esc(x.username)}${x.you ? `<span class="tag">You</span>` : ""}</div>
        <div class="t2">${esc(accessSummary(x))}</div>
        <div class="t2">${signInText(x)}</div></div>
      <div class="row-actions">
        ${x.managed_by_sso ? "" : `<button class="btn plain" data-u="edit" data-id="${esc(x.id)}">${x.role === "customer" ? "Change" : "Rights"}</button>`}
        ${x.you ? "" : `<button class="icon-btn" data-u="menu" data-id="${esc(x.id)}" aria-label="More for ${esc(x.username)}" aria-haspopup="menu">${ic("dots")}</button>`}
      </div></div>`;
  const staff = found.filter((x) => x.role !== "customer"), theirs = found.filter((x) => x.role === "customer");
  const invites = u.invites.map((iv) => `
    <div class="li person"><span class="avatar-ic">${ic("link")}</span>
      <div class="txt"><div>${iv.kind === "reset" ? `Sign-in reset for <b>${esc(iv.username)}</b>` : `New ${iv.role === "admin" ? "admin" : iv.role === "customer" ? "customer account" : "user"}`}</div>
        <div class="t2">${iv.kind === "new" ? `${esc(accessSummary(iv))} · ` : ""}made by ${esc(iv.by)} · expires ${esc(until(iv.expires))}</div></div>
      <div class="row-actions"><button class="btn plain" data-u="withdraw" data-id="${esc(iv.id)}">Withdraw</button></div></div>`).join("");
  return `${u.users.length > 8 ? filterBox("people", "Search people") : ""}
    <section class="card"><h2>Your team</h2>${staff.map(row).join("") || `<div class="empty">Nobody matches "${esc(q)}".</div>`}
      <div class="card-actions"><span class="muted">Everyone signs in with a password and an authenticator app, or through single sign-on.</span><div class="right">
        <button class="btn filled" data-u="invite">${ic("plus", "xs")}Invite person</button></div></div></section>
    ${theirs.length ? `<section class="card"><h2>Customers' people</h2>${theirs.map(row).join("")}
      <div class="card-actions"><span class="muted">They see only their own customer's homes.</span><div class="right"><a class="btn plain" href="#/customers">Customers</a></div></div></section>` : ""}
    ${invites ? `<section class="card"><h2>Open invite links</h2>${invites}</section>` : ""}`;
}

function until(t) {
  const h = Math.round((new Date(t) - Date.now()) / 3600000);
  return h <= 1 ? "within an hour" : `in ${h} hours`;
}

// accessDialog edits a role and rights. Resolves to {role, access}, or
// {role, customer, level} for a customer's person, or null.
function accessDialog(title, init, okLabel) {
  return new Promise((resolve) => {
    const cur = {};
    for (const g of init.access || []) cur[g.group ? `g:${g.group}` : `i:${g.instance}`] = g.level;
    const theirs = init.role === "customer" ? customerOf(init) : { id: "", level: "view" };
    const sel = (key, name) => `<select data-k="${esc(key)}" aria-label="Level for ${esc(name)}">
      <option value="">No access</option>${LEVELS.map((l) => `<option value="${l}" ${cur[key] === l ? "selected" : ""}>${LEVEL_LABEL[l]}</option>`).join("")}</select>`;
    const groups = S.groups.map((g) => {
      const n = homesOf(g.id).length;
      return `<div class="acc-row" data-name="${esc(g.name.toLowerCase())}"><span>${ic("folder", "s")}<b>${esc(g.name)}</b> <span class="muted">${plural(n, "home")}</span></span>${sel(`g:${g.id}`, g.name)}</div>`;
    }).join("");
    const insts = [...S.instances].sort((a, b) => (groupName(a.group) || "￿").localeCompare(groupName(b.group) || "￿") || byName(a, b))
      .map((i) => `<div class="acc-row" data-name="${esc(`${i.name} ${groupName(i.group)}`.toLowerCase())}"><span>${esc(i.name)}${i.group ? ` <span class="muted">· ${esc(groupName(i.group))}</span>` : ""}</span>${sel(`i:${i.id}`, i.name)}</div>`).join("");
    const choice = (v, t1, t2) => `<label class="choice"><input type="radio" name="role" value="${v}" ${init.role === v ? "checked" : ""}><div><div class="t1">${t1}</div><div class="t2">${t2}</div></div></label>`;
    const d = openDialog(esc(title), `
      <div class="choices">
        ${choice("user", "Staff", "Only the customers and homes you choose below.")}
        ${choice("admin", "Admin", "Everything, including people, customers and settings.")}
        ${S.groups.length ? choice("customer", "Customer", "A person of one customer. They see only that customer's homes, in a simpler view.") : ""}
      </div>
      <div id="acc-cust" ${init.role === "customer" ? "" : "hidden"}>
        <div class="field"><label for="acc-c">Customer</label><select id="acc-c" class="select">${S.groups.map((g) => `<option value="${esc(g.id)}" ${theirs.id === g.id ? "selected" : ""}>${esc(g.name)}</option>`).join("")}</select></div>
        ${["view", "update"].map((l) => `<label class="radio"><input type="radio" name="clevel" value="${l}" ${theirs.level === l ? "checked" : ""}><span><span class="t1">${LEVEL_TEXT[l]}</span><span class="muted">${l === "view" ? "See their homes, updates and history." : "Also install updates, check now and back up."}</span></span></label>`).join("")}
      </div>
      <div id="acc-rights" ${init.role === "user" ? "" : "hidden"}>
        <dl class="legend">${LEVELS.map((l) => `<dt>${LEVEL_LABEL[l]}</dt><dd>${LEVEL_HINT[l]}</dd>`).join("")}</dl>
        ${groups ? `<h3 class="acc-h">Customers</h3>${groups}` : ""}
        ${insts ? `<h3 class="acc-h">Single homes</h3><p class="muted acc-note">Adds to what the home's customer gives. The highest level counts.</p>
          ${S.instances.length > 8 ? `<label class="fbox">${ic("magnify", "s")}<input type="search" data-dfilter placeholder="Search homes" aria-label="Search homes"></label>` : ""}${insts}` : `<p class="muted">Add homes first.</p>`}
      </div>`,
      `<button class="btn plain" data-x="cancel">Cancel</button><button class="btn filled" data-x="ok">${esc(okLabel)}</button>`);
    d.el.querySelector(".dialog").classList.add("wide-dialog");
    d.body.addEventListener("change", (e) => {
      if (e.target.name !== "role") return;
      $("#acc-rights").hidden = e.target.value !== "user";
      $("#acc-cust").hidden = e.target.value !== "customer";
    });
    const done = (v) => { closeDialog(); resolve(v); };
    d.actions.querySelector("[data-x=cancel]").onclick = () => done(null);
    d.el.querySelector("[data-close]").onclick = () => done(null);
    d.actions.querySelector("[data-x=ok]").onclick = () => {
      const role = d.body.querySelector("input[name=role]:checked").value;
      if (role === "customer") return done({ role, customer: $("#acc-c").value, level: d.body.querySelector("input[name=clevel]:checked").value });
      const access = [];
      d.body.querySelectorAll("select[data-k]").forEach((s) => {
        if (!s.value) return;
        const [kind, id] = [s.dataset.k.slice(0, 1), s.dataset.k.slice(2)];
        access.push(kind === "g" ? { group: id, level: s.value } : { instance: id, level: s.value });
      });
      done({ role, access });
    };
  });
}

function linkDialog(title, text, token) {
  const link = `${location.origin}${location.pathname}#/invite/${token}`;
  const d = openDialog(esc(title), `<p class="muted" style="margin-top:0">${text}</p>
    <div class="copybox"><span class="mono" id="inv-link">${esc(link)}</span>
      <button class="icon-btn sm" data-x="copy" aria-label="Copy link">${ic("copy", "s")}</button></div>
    <p class="muted small">Works once and expires in 48 hours. Send it through a channel you trust; anyone with the link can use it.</p>`,
    `<span></span><button class="btn filled" data-x="done">Done</button>`);
  d.body.querySelector("[data-x=copy]").onclick = () => copyText(link, $("#inv-link"));
  d.actions.querySelector("[data-x=done]").onclick = closeDialog;
}

async function userAction(kind, el) {
  const id = el.dataset.id;
  const user = S.users && S.users.users.find((x) => x.id === id);
  try {
    if (kind === "invite" || kind === "invite-cust") {
      const g = kind === "invite-cust" && S.groups.find((x) => x.id === id);
      const init = g ? { role: "customer", customer: g.id, level: g.sso_level || "view" } : { role: "user", access: [] };
      const v = await accessDialog(g ? `Invite someone of ${g.name}` : "Invite person", init, "Make invite link");
      if (!v) return;
      if (v.role === "admin") {
        const s = await stepUpDialog("Invite an admin", "An admin can do everything. Confirm it's you.", "Make invite link");
        if (!s) return;
        Object.assign(v, s);
      }
      const r = await api("POST", "/api/invites", v);
      linkDialog("Invite link", `Send this link to the person you invite. They choose a username and password, and set up their authenticator app.`, r.token);
    } else if (kind === "edit" && user) {
      const v = await accessDialog(`Rights of ${user.username}`, user, "Save");
      if (!v) return;
      if (v.role === "admin" && user.role !== "admin") {
        const s = await stepUpDialog(`Make ${esc(user.username)} an admin?`, "An admin can do everything. Confirm it's you.", "Make admin");
        if (!s) return;
        Object.assign(v, s);
      }
      await api("PATCH", `/api/users/${encodeURIComponent(id)}`, v);
      toast("Rights saved");
    } else if (kind === "menu" && user) {
      const items = [];
      if (!user.managed_by_sso) items.push({ icon: "key", label: "Reset sign-in", run: () => userAction("reset", el) });
      items.push({ icon: "close", label: "Remove", danger: true, run: () => userAction("remove", el) });
      openMenu(el, items);
      return;
    } else if (kind === "reset" && user) {
      const s = await stepUpDialog(`Reset sign-in for ${esc(user.username)}?`,
        "You get a link with which they set a new password and authenticator app. Their passkeys are removed and they are logged out once they use it.", "Make reset link");
      if (!s) return;
      const r = await api("POST", `/api/users/${encodeURIComponent(id)}/reset`, s);
      linkDialog("Reset link", `Send this link to ${esc(user.username)}.`, r.token);
    } else if (kind === "remove" && user) {
      if (!(await confirmDialog(`Remove ${user.username}?`, "They are logged out and can no longer sign in. The activity log keeps their name.", "Remove", true))) return;
      await api("DELETE", `/api/users/${encodeURIComponent(id)}`);
      toast("Person removed");
    } else if (kind === "withdraw") {
      await api("DELETE", `/api/invites/${encodeURIComponent(id)}`);
      toast("Link withdrawn");
    } else if (kind === "g-add") {
      const name = await promptDialog("Add a customer", "Name", "");
      if (!name) return;
      const g = await api("POST", "/api/groups", { name });
      toast("Customer added");
      if (g && g.id) location.hash = `#/customers/${encodeURIComponent(g.id)}`;
    } else if (kind === "g-rename") {
      const g = S.groups.find((x) => x.id === id);
      const name = g && (await promptDialog("Rename customer", "Name", g.name));
      if (!name) return;
      await api("PATCH", `/api/groups/${encodeURIComponent(id)}`, { name });
    } else if (kind === "g-delete") {
      const g = S.groups.find((x) => x.id === id);
      if (!g || !(await confirmDialog(`Remove ${g.name}?`, "Its homes stay, without a customer. Its people's accounts and invite links are removed, and so are rights given to your team on this customer.", "Remove", true))) return;
      await api("DELETE", `/api/groups/${encodeURIComponent(id)}`);
      toast("Customer removed");
      location.hash = "#/customers";
    }
  } catch (err) {
    toast(err.message);
  }
  await loadInstances();
  await loadUsers();
  renderShell();
}

function moveDialog(inst) {
  return new Promise((resolve) => {
    const d = openDialog(`Move ${esc(inst.name)}`, `<div class="field"><label for="mg">Customer</label>
      <select id="mg" class="select"><option value="">No customer</option>${S.groups.map((g) => `<option value="${esc(g.id)}" ${inst.group === g.id ? "selected" : ""}>${esc(g.name)}</option>`).join("")}</select>
      <span class="hint">The old customer's people lose access right away, a waiting connection key stops working and open sessions end. Your team's rights on a customer count for its homes.</span></div>`,
      `<button class="btn plain" data-x="cancel">Cancel</button><button class="btn filled" data-x="ok">Move</button>`);
    const done = (v) => { closeDialog(); resolve(v); };
    d.actions.querySelector("[data-x=cancel]").onclick = () => done(null);
    d.el.querySelector("[data-close]").onclick = () => done(null);
    d.actions.querySelector("[data-x=ok]").onclick = () => done($("#mg").value);
  });
}

// ---- invite links (not signed in) ----------------------------------------------------

async function renderInvite(token) {
  if (S.me.logged_in) {
    app().innerHTML = onboardCard("inv-form", `
      <h2 style="margin:0 0 8px;font-size:24px;font-weight:400">Invite link</h2>
      <p class="muted">You are logged in as <b>${esc(S.me.user.username)}</b>. Log out first to use this link, or open it in a private window.</p>`,
      `<a class="btn plain" href="#/fleet">Back to the overview</a><div class="right"><button class="btn filled" type="button" id="inv-out">Log out</button></div>`);
    $("#inv-out").onclick = async () => { await api("POST", "/api/logout").catch(() => {}); await loadMe(); render(); };
    return;
  }
  let iv;
  try { iv = await api("POST", "/api/invite/check", { token }); }
  catch (err) {
    app().innerHTML = onboardCard("inv-form", `<h2 style="margin:0 0 8px;font-size:24px;font-weight:400">Link not valid</h2><p class="form-error">${esc(err.message)}</p>`,
      `<span></span><div class="right"><a class="btn filled" href="#/">Go to login</a></div>`);
    return;
  }
  const reset = iv.kind === "reset";
  const draw = () => {
    app().innerHTML = onboardCard("inv-form", `
      <h2 style="margin:0 0 8px;font-size:24px;font-weight:400">${reset ? "Set a new password" : "Join HassFleet"}</h2>
      <p class="muted" style="margin-top:0">${reset ? `For <b>${esc(iv.username)}</b>. Afterwards you set up your authenticator app again; your passkeys are removed.`
        : `${esc(iv.by)} invited you${iv.role === "admin" ? " as an <b>admin</b>" : ""}. Choose a username and password; next you set up an authenticator app.`}</p>
      <p class="form-error" id="inv-err" role="alert" hidden></p>
      ${reset ? `<input type="text" autocomplete="username" value="${esc(iv.username)}" hidden>` : `<div class="field"><label for="iu">Username</label><input id="iu" autocomplete="username" maxlength="40" required></div>`}
      <div class="field"><label for="ip">Password</label><input id="ip" type="password" autocomplete="new-password" required><span class="hint">At least 10 characters.</span></div>
      <div class="field"><label for="ip2">Repeat password</label><input id="ip2" type="password" autocomplete="new-password" required></div>`,
      `<span class="muted" style="font-size:14px">Link expires ${esc(until(iv.expires))}</span><div class="right"><button class="btn filled" type="submit">Continue</button></div>`);
    ($("#iu") || $("#ip")).focus();
    $("#inv-form").addEventListener("submit", async (e) => {
      e.preventDefault();
      const fail = (msg) => { const box = $("#inv-err"); box.textContent = msg; box.hidden = false; box.scrollIntoView({ block: "nearest" }); };
      if ($("#ip").value !== $("#ip2").value) return fail("The passwords do not match.");
      try {
        await api("POST", "/api/invite/accept", { token, username: reset ? "" : $("#iu").value.trim(), password: $("#ip").value });
        history.replaceState(null, "", location.pathname + "#/fleet");
        await loadMe();
        render();
      } catch (err) { fail(err.message); }
    });
  };
  draw();
}

// ---- WebAuthn: convert between JSON (base64url) and browser buffers -------------

function b64uToBuf(s) {
  const b = atob(s.replace(/-/g, "+").replace(/_/g, "/") + "===".slice((s.length + 3) % 4));
  return Uint8Array.from(b, (c) => c.charCodeAt(0)).buffer;
}
function bufToB64u(buf) {
  return btoa(String.fromCharCode(...new Uint8Array(buf))).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}
function creationOptions(o) {
  return { ...o, challenge: b64uToBuf(o.challenge), user: { ...o.user, id: b64uToBuf(o.user.id) },
    excludeCredentials: (o.excludeCredentials || []).map((c) => ({ ...c, id: b64uToBuf(c.id) })) };
}
function requestOptions(o) {
  return { ...o, challenge: b64uToBuf(o.challenge), allowCredentials: (o.allowCredentials || []).map((c) => ({ ...c, id: b64uToBuf(c.id) })) };
}
function attestationJSON(c) {
  return { id: c.id, rawId: bufToB64u(c.rawId), type: c.type, authenticatorAttachment: c.authenticatorAttachment || undefined,
    clientExtensionResults: c.getClientExtensionResults(),
    response: { clientDataJSON: bufToB64u(c.response.clientDataJSON), attestationObject: bufToB64u(c.response.attestationObject),
      transports: c.response.getTransports ? c.response.getTransports() : [] } };
}
function assertionJSON(c) {
  return { id: c.id, rawId: bufToB64u(c.rawId), type: c.type, authenticatorAttachment: c.authenticatorAttachment || undefined,
    clientExtensionResults: c.getClientExtensionResults(),
    response: { clientDataJSON: bufToB64u(c.response.clientDataJSON), authenticatorData: bufToB64u(c.response.authenticatorData),
      signature: bufToB64u(c.response.signature), userHandle: c.response.userHandle ? bufToB64u(c.response.userHandle) : null } };
}

// ---- events ------------------------------------------------------------------------------

async function refreshAll(poll = false) {
  if (!S.me || !S.me.logged_in) return; // a check that was due after logging out
  try {
    await loadInstances(poll);
    if (wantsEvents()) S.events = await api("GET", "/api/events", undefined, poll);
    if (route() === "instance") await loadHistory(S.detailId, poll);
  } catch (_) { /* shown on next render */ }
  if (!S.me || !S.me.logged_in || !S.me.setup_done || $("#dialog")) return;
  if ($(".appbar")) {
    $("#nav-main").innerHTML = navHtml();
    renderPage();
  } else {
    renderShell();
  }
}

// jumpTo shows a part of the page below the header.
function jumpTo(id) {
  const el = document.getElementById(`sec-${id}`);
  if (el) el.scrollIntoView({ behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth", block: "start" });
}

function rowMenu(inst, anchor) {
  const id = inst.id, onPage = route() === "instance";
  const page = () => { location.hash = `#/instance/${encodeURIComponent(id)}`; };
  const items = [];
  if (!onPage) items.push({ icon: "info", label: "Details", run: page });
  if (haURL(inst)) items.push({ icon: "open", label: "Open Home Assistant", run: () => openHA(inst) });
  else if (!canOpenThrough(inst) && can(inst, "manage")) items.push({ icon: "open", label: "Open Home Assistant…", run: () => addressDialog(inst) });
  if (canOpenThrough(inst)) items.push({ icon: "open", label: "Open through HassFleet", run: () => openThrough(inst) });
  if (problems(inst) && !onPage) items.push({ icon: "wrench", label: `Repairs (${problems(inst)})`, run: () => { S.jump = "repairs"; page(); } });
  if (canRestartNow(inst)) items.push({ icon: "restart", label: "Restart…", run: () => restartDialog([inst]) });
  if (canBackupNow(inst)) items.push({ icon: "backup", label: "Back up now…", run: () => backupDialog([inst]) });
  if (can(inst, "update")) items.push({ icon: "refresh", label: "Check now", run: async () => { await api("POST", `/api/instances/${id}/refresh`).catch((err) => toast(err.message)); refreshAll(); } });
  if (can(inst, "manage")) items.push({ icon: "pencil", label: "Rename", run: async () => {
    const name = await promptDialog("Rename home", "Name", inst.name);
    if (name !== null) { await api("PATCH", `/api/instances/${id}`, { name }).catch((err) => toast(err.message)); refreshAll(); }
  } });
  if (can(inst, "manage")) items.push({ icon: "link", label: "Home Assistant address", run: () => addressDialog(inst) });
  if (inst.mode === "direct" && can(inst, "manage")) items.push({ icon: "key", label: "Address and token", run: () => tokenDialog(inst) });
  if (isAdmin() && S.groups.length) items.push({ icon: "folder", label: "Move to customer", run: async () => {
    const group = await moveDialog(inst);
    if (group !== null) { await api("PATCH", `/api/instances/${id}`, { group }).catch((err) => toast(err.message)); refreshAll(); }
  } });
  if (inst.mode !== "direct" && can(inst, "manage")) items.push({ icon: "lan", label: "New connection key", run: () => openAddWizard(inst) });
  if (can(inst, "manage")) items.push({ icon: "close", label: "Remove", danger: true, run: () => removeHome(inst) });
  openMenu(anchor, items);
}

async function removeHome(inst) {
  const n = (inst.copies || []).length;
  const ok = await confirmDialog(`Remove ${inst.name}?`, `HassFleet stops watching this home and its connector is disconnected. You can add it again later with a new key.${n ? ` The ${n} backup cop${n === 1 ? "y" : "ies"} in HassFleet are deleted; download them first if you want to keep them.` : ""}`, "Remove", true);
  if (!ok) return;
  await api("DELETE", `/api/instances/${inst.id}`).catch((err) => toast(err.message));
  if (route() === "instance") location.hash = "#/fleet";
  refreshAll();
}

document.addEventListener("click", (e) => {
  const u = e.target.closest("[data-u]");
  if (u && !u.closest(".popmenu")) { e.preventDefault(); e.stopPropagation(); userAction(u.dataset.u, u); return; }
  const sec = e.target.closest("[data-sec]");
  if (sec) { e.preventDefault(); securityAction(sec.dataset.sec, sec); }
});

document.addEventListener("click", (e) => {
  if (!e.target.closest(".gsearch") && !e.target.closest("[data-a=search]")) { const r = $("#gresults"); if (r) r.hidden = true; }
  if (e.target.closest("#gresults a")) {
    $("#gresults").hidden = true;
    $("#gsearch").value = "";
    $(".appbar").classList.remove("searching");
  }
});

document.addEventListener("click", async (e) => {
  const el = e.target.closest("[data-a]");
  if (!el || el.closest(".popmenu")) return;
  const a = el.dataset.a, id = el.dataset.id;
  const inst = id ? S.instances.find((i) => i.id === id) : null;
  if (a === "pick") {
    const set = S.pickedUpdates[id] || (S.pickedUpdates[id] = new Set());
    if (el.checked) set.delete(el.dataset.e); else set.add(el.dataset.e);
    return renderPage();
  }
  e.preventDefault();
  switch (a) {
    case "account": accountMenu(el); break;
    case "search": {
      const open = $(".appbar").classList.toggle("searching");
      if (open) $("#gsearch").focus();
      else $("#gresults").hidden = true;
      break;
    }
    case "logout": logOut(); break;
    case "add": openAddWizard(); break;
    case "add-home": openAddWizard(null, el.dataset.group); break;
    case "more-homes": openMenu(el, [
      { icon: "backup", label: "Back up several homes…", run: () => backupDialog(S.instances.filter((i) => can(i, "update") && i.status && i.status.backup.available)) },
      { icon: "restart", label: "Restart several homes…", run: () => restartDialog(S.instances.filter((i) => can(i, "update"))) },
    ]); break;
    case "customer-menu": openMenu(el, [
      { icon: "pencil", label: "Rename", run: () => userAction("g-rename", el) },
      { icon: "close", label: "Remove customer", danger: true, run: () => userAction("g-delete", el) },
    ]); break;
    case "tile": S.tile = S.tile === el.dataset.tile ? "" : el.dataset.tile; renderPage(); $(`[data-tile="${el.dataset.tile}"]`)?.focus(); break;
    case "show-all": S.showAll[el.dataset.key] = true; renderPage(); break;
    case "goto": {
      const hash = `#/instance/${encodeURIComponent(id)}`;
      if (location.hash === hash) { if (el.dataset.to) jumpTo(el.dataset.to); break; }
      S.jump = el.dataset.to;
      location.hash = hash;
      break;
    }
    case "jump": jumpTo(el.dataset.to); break;
    case "address": if (inst) addressDialog(inst); break;
    case "remove-home": if (inst) removeHome(inst); break;
    case "mail-add": if (addEmail()) renderPage(); $("#c-mail")?.focus(); break;
    case "mail-del": {
      const d = readCustomerForm();
      if (!d) break;
      d.alert_emails = d.alert_emails.filter((_, n) => n !== +el.dataset.n);
      renderPage();
      break;
    }
    case "copy-callback": copyText($("#so-cb").textContent, $("#so-cb")); break;
    case "sso-test": testSSO(); break;
    case "trend": {
      try { localStorage.setItem("hf-trend", el.dataset.range); } catch (_) { /* not saved */ }
      await loadHistory(S.detailId);
      renderPage();
      $(`[data-a=trend][data-range="${el.dataset.range}"]`)?.focus();
      break;
    }
    case "trend-table": S.trendTable = !S.trendTable; renderPage(); $("[data-a=trend-table]")?.focus(); break;
    case "backup-toggle": S.backupFirst = !S.backupFirst; renderPage(); break;
    case "whats-new": showWhatsNew(true); break;
    case "check-all": {
      toast("Looking for new versions on all homes…");
      const res = await Promise.all(S.instances.filter((i) => can(i, "update")).map((i) => api("POST", `/api/instances/${i.id}/refresh`).catch((err) => ({ name: i.name, check_note: err.message }))));
      // Name the homes and say why, grouped by reason.
      const why = new Map();
      for (const v of res) if (v.check_note) why.set(v.check_note, [...(why.get(v.check_note) || []), v.name]);
      toast(why.size ? "Checked. " + [...why].map(([note, names]) => `On ${andList(names)}: ${note}.`).join(" ") : "Checked. New versions can take a minute to appear.");
      refreshAll();
      setTimeout(() => refreshAll(true), 50000);
      break;
    }
    case "refresh": {
      el.disabled = true; el.textContent = "Checking…";
      try {
        const v = await api("POST", `/api/instances/${id}/refresh`);
        toast(v.check_note ? "Checked, but " + v.check_note + "." : "Checked. New versions can take a minute to appear.");
      } catch (err) { toast(err.message); }
      refreshAll();
      setTimeout(() => refreshAll(true), 50000);
      break;
    }
    case "rekey": if (inst) openAddWizard(inst); break;
    case "repair": if (inst) repairDialog(inst, el.dataset.k, +el.dataset.n); break;
    case "token": if (inst) tokenDialog(inst); break;
    case "restart": if (inst) restartDialog([inst]); break;
    case "backup": if (inst) backupDialog([inst]); break;
    case "logs": if (inst) logDialog(inst); break;
    case "open-through": if (inst) openThrough(inst); break;
    case "open-close": {
      if (!inst || !(await confirmDialog(`Close ${inst.name} for everyone?`, "Everyone who has it open through HassFleet is disconnected right away. What they did not save there is lost.", "Close all", true))) break;
      try { await api("DELETE", `/api/instances/${id}/open`); toast("Closed"); } catch (err) { toast(err.message); }
      refreshAll();
      break;
    }
    case "open-toggle": {
      if (!inst) break;
      const on = !inst.open.on;
      const g = S.groups.find((x) => x.id === inst.group);
      if (on && !(await confirmDialog(`Open ${inst.name} through HassFleet?`, `Everyone who may manage ${esc(inst.name)} in HassFleet${g && g.allow_open ? `, and ${esc(g.name)}'s people,` : ""} can then reach its Home Assistant from anywhere HassFleet can be reached. Home Assistant sees them come from the connector, so on the local network: users who may only log in locally can log in too.`, "Switch on"))) break;
      try { await api("PUT", `/api/instances/${id}/open`, { on }); toast(on ? "Switched on" : "Switched off"); } catch (err) { toast(err.message); }
      refreshAll();
      break;
    }
    case "copy-toggle": {
      if (!inst) break;
      const on = !inst.copy_backups;
      if (on && !(await confirmDialog(`Keep copies of ${inst.name}'s backups?`,
        `HassFleet copies each new backup of ${esc(inst.name)}, starting with the newest one now, and keeps ${keepText()}. A backup holds everything of that Home Assistant, including passwords: only people who may manage it can download the copies.${inst.copies_allowed ? "" : " " + esc(copiesHint(inst))}`, "Keep copies"))) break;
      try { await api("PUT", `/api/instances/${id}/copy-backups`, { on }); toast(on ? "Copies switched on" : "Copies switched off. The copies HassFleet has stay."); }
      catch (err) { toast(err.message); }
      refreshAll();
      break;
    }
    case "skip": {
      if (!inst || !inst.status) break;
      const ids = inst.status.updates.filter((u) => !u.can_install).map((u) => u.entity_id);
      const ok = await confirmDialog(`Skip ${ids.length === 1 ? "this update" : `${ids.length} updates`}?`,
        `Home Assistant hides ${ids.length === 1 ? "this version" : "these versions"} until a newer one comes out. You can still install ${ids.length === 1 ? "it" : "them"} on the device itself.`, "Skip");
      if (!ok) break;
      try { await api("POST", `/api/instances/${id}/skip`, { entity_ids: ids }); toast("Skipped. They come back when a newer version is out."); }
      catch (err) { toast(err.message); }
      refreshAll();
      break;
    }
    case "install": {
      if (!inst || !inst.status) break;
      const unpicked = S.pickedUpdates[id] || new Set();
      const ids = inst.status.updates.filter((u) => u.can_install && !u.in_progress && !unpicked.has(u.entity_id)).map((u) => u.entity_id);
      const names = inst.status.updates.filter((u) => ids.includes(u.entity_id)).map((u) => esc(u.title)).join(", ");
      const reboot = inst.status.updates.some((u) => ids.includes(u.entity_id) && (u.kind === "os" || u.kind === "core"));
      const ok = await confirmDialog(`Update ${inst.name}?`,
        `${names}.${S.backupFirst ? " A backup is made first where possible." : ""}${reboot ? " Home Assistant restarts during this update." : ""}${reboot && inst.copying ? ` ${COPY_CUT}` : ""}`, "Update");
      if (!ok) break;
      try { await api("POST", `/api/instances/${id}/install`, { entity_ids: ids, backup: S.backupFirst }); toast(`Updating ${inst.name}…`); }
      catch (err) { toast(err.message); }
      refreshAll();
      break;
    }
    case "row-menu": if (inst) rowMenu(inst, el); break;
  }
});

document.addEventListener("input", (e) => {
  const t = e.target;
  if (t.id === "gsearch") return searchResults();
  if (t.dataset.filter) { S.filters[t.dataset.filter] = t.value; renderPage(); return; }
  if (t.dataset.dfilter !== undefined) {
    // A search box in a dialog hides rows; what is ticked stays ticked.
    const q = t.value.trim().toLowerCase();
    $("#dlg-b").querySelectorAll("[data-name]").forEach((row) => { row.hidden = !row.dataset.name.includes(q); });
  }
  if (t.closest("#cust-form")) readCustomerForm();
  if (t.closest("#sso-form")) {
    readSSOForm();
    if (t.id === "so-base") $("#so-cb").textContent = callbackURL(t.value.trim());
  }
});

// Which folded parts are open, so a refresh leaves them that way.
document.addEventListener("toggle", (e) => {
  const d = e.target;
  if (d.dataset && d.dataset.key) S.open[d.open ? "add" : "delete"](d.dataset.key);
}, true);

document.addEventListener("submit", async (e) => {
  if (e.target.id === "nt-form") {
    e.preventDefault();
    try { await saveNotify(); renderPage(); } catch (err) { toast(err.message); }
  }
  if (e.target.id === "cust-form") {
    e.preventDefault();
    try { await saveCustomer(); renderPage(); } catch (err) { toast(err.message); }
  }
  if (e.target.id === "sso-form") {
    e.preventDefault();
    try { await saveSSO(); renderPage(); } catch (err) { toast(err.message); }
  }
  if (e.target.id === "set-form") {
    e.preventDefault();
    try {
      await api("PUT", "/api/settings", { public_address: $("#pa").value, poll_seconds: +$("#ps").value, backup_days: +$("#bd").value, keep_copies: S.settings.keep_copies });
      S.settings = await api("GET", "/api/settings");
      toast("Settings saved");
    } catch (err) { toast(err.message); }
  }
  if (e.target.id === "od-form") {
    e.preventDefault();
    try {
      const r = await api("PUT", "/api/settings/open", { domain: $("#od").value });
      S.settings = await api("GET", "/api/settings");
      await loadInstances();
      renderPage();
      toast(r.domain ? "Saved. Test shows whether the domain leads here." : "Saved");
    } catch (err) { toast(err.message); }
  }
  if (e.target.id === "bk-form") {
    e.preventDefault();
    const s = S.settings;
    const keep = +$("#kc").value;
    const drop = S.instances.reduce((n, i) => n + copiesDropped(i.copies || [], keep), 0);
    if (drop && !(await confirmDialog("Remove older copies?", `Keeping ${keep} per home removes ${drop} older cop${drop === 1 ? "y" : "ies"} now.`, "Remove", true))) return;
    try {
      await api("PUT", "/api/settings", { public_address: s.public_address, poll_seconds: s.poll_seconds, backup_days: s.backup_days, keep_copies: keep });
      S.settings = await api("GET", "/api/settings");
      await loadInstances();
      toast("Settings saved");
      renderPage();
    } catch (err) { toast(err.message); }
  }
  if (e.target.id === "sb-form") {
    e.preventDefault();
    const pw = $("#sbp").value;
    if (pw !== $("#sbp2").value) { toast("The passwords do not match."); return; }
    try {
      if (!(await downloadSelfBackup(pw))) return;
      S.settings = await api("GET", "/api/settings");
      renderPage();
      toast("Downloaded. Keep the file and its password somewhere else than on this machine.");
    } catch (err) { toast(err.message); }
  }
  if (e.target.id === "pw-form") {
    e.preventDefault();
    try {
      await api("POST", "/api/password", { current: $("#pc").value, code: $("#pk").value.trim(), new: $("#pn").value });
      toast("Password changed");
      $("#pc").value = ""; $("#pk").value = ""; $("#pn").value = "";
      S.security = await api("GET", "/api/security").catch(() => S.security);
      renderPage();
    } catch (err) { toast(err.message); }
  }
});

document.addEventListener("keydown", (e) => {
  if (e.key === "Escape" && $(".popmenu")) return closeMenu();
  if (e.key === "Escape" && $("#dialog")) $("#dialog [data-close]")?.click();
  if (e.target.id === "gsearch") {
    if (e.key === "Enter") $("#gresults a")?.click();
    if (e.key === "Escape") { e.target.value = ""; searchResults(); }
  }
});

window.addEventListener("hashchange", async () => {
  closeMenu();
  S.showAll = {};
  if (route() === "invite" || (S.me && !S.me.logged_in)) return render();
  // What was typed for one customer or page is not carried to the next.
  if (route() !== "customer") { S.custDraft = null; S.filters.customer = ""; }
  else if (S.custDraft && S.custDraft.id !== S.custId) { S.custDraft = null; S.filters.customer = ""; }
  await loadRouteData();
  if (S.me && S.me.logged_in && S.me.setup_done) {
    renderShell();
    if (S.jump && route() === "instance") jumpTo(S.jump);
    else window.scrollTo(0, 0);
    S.jump = "";
  }
});

document.addEventListener("input", (e) => {
  if (e.target.closest("#nt-form")) S.notifyDraft = readNotifyForm();
});
document.addEventListener("click", (e) => {
  const b = e.target.closest("[data-nt]");
  if (b && b.dataset.nt === "weekly") sendWeekly();
  else if (b) testNotify(b.dataset.nt === "test-ha" ? "ha" : "mail");
});
document.addEventListener("change", (e) => {
  if (e.target.closest("#nt-form")) {
    S.notifyDraft = readNotifyForm();
    if (e.target.id === "nhi") {
      S.notifyDraft.ha_service = "";
      if (e.target.value) loadNotifyServices(e.target.value); else renderPage();
    }
    if (["nha", "nml", "nwk"].includes(e.target.id)) renderPage();
  }
  if (e.target.closest("#cust-form")) readCustomerForm();
  if (e.target.closest("#sso-form")) readSSOForm();
  if (e.target.name === "theme") setTheme(e.target.value);
});

// Keep the fleet fresh while the page is open.
// Every 15 seconds, or every 3 while an instance restarts or backs up.
let lastPoll = Date.now();
setInterval(() => {
  if (document.hidden || !S.me || !S.me.logged_in || !S.me.setup_done) return;
  if ($("#dialog") || $(".popmenu") || $(".plot.on") || document.activeElement?.closest("form")) return;
  if (Date.now() - lastPoll < 15000 && !S.instances.some((i) => i.restarting || i.backing_up || i.copying)) return;
  lastPoll = Date.now();
  refreshAll(true);
}, 3000);

(async function boot() {
  try {
    await loadMe();
    const sso = ssoResult();
    S.loginError = sso.error;
    if (S.me.logged_in && S.me.setup_done) {
      await loadInstances();
      await loadRouteData();
    }
    render();
    if (S.me.logged_in && S.me.setup_done) {
      if (sso.error) toast(sso.error);
      else if (sso.purpose === "link") toast(S.security && S.security.sso && S.security.sso.linked ? `${sentence(ssoLabel())} is connected to your account.` : "Not connected.");
      else if (sso.purpose === "confirm") toast("Confirmed. Now do that once more.");
      if (route() !== "invite") showWhatsNew();
    }
  } catch (err) {
    app().innerHTML = `<div class="boot">Cannot reach HassFleet: ${esc(err.message)}</div>`;
  }
})();
