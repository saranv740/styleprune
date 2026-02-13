### **Goal**:
There are tools like postcss/purge-css to remove the unused css classes. These libraries run during build time and don't compile the ununsed css in the final bundle. I want to design a cli tool that runs on the scss and css files, including module.(s)css files and statically analyze the css and remove unused styles. Also the cli itself need not to be in javascript, more efficient languages like golang can also be used.
### Constraints
1. Project contains mix of scss, partials and .module.scss files.
2. Styles are used in many ways. as far a I observed, these are the techniques used for styling. consider each of the following line as a non-exhaustive list of cases:
```javascript
	const App = (props) => {
		const [currentTab, setCurrentTab] = useState('profile');
		return (
		// using modules
			<div className={styles.profileInfo}/>
			// using square bracket notation
			<div className={styles['profileInfo']}/>
			// using global classNames
			<div className={'profileInfo'}/>
			// passing className from parent to child
			<div className={props.className}/>
			<div className={styles[props.customClass]}/> 
			// using combination of module and global class name
			<div className={`ProfileContainer ${styles.profileInfo}`}/>
			// current tab might be prop or state
			<div className={`user-tab-${currentTab}`}/>
			// tier might come from api
			<div className={styles["tier__" + tier]}/>
		)
	}
```
3. The style import not on consistent format. some places import styles like: import accountStyles from '../file/path' and used as accountStyles.someName.
4. The global scss files including partials compile to 15k LOC after build. I want to equally concentrate on global and partials also.
5. All scss files might use @import, @use or @forward tags. consider each of following as a non-exhaustive list of cases:
```scss
   @import "../path/to/file";
   @use "../path/to/file" as fonts;
   @use "../path/to/file" as *;
   @use "../path/to/file";
   @forward "../path/to/file"
```
6. A single .module.scss file could be imported by multiple components. Here we can be sure that .module.scss file classes will be always accessed along with an alias like `styles.myAccount` and import is always consistent like `import [someName] from '/path/to/file'`
7. A single .scss file could be imported by multiple components. Here the import is always  like `import '/path/to/file'`
8. The imports can be configured with an alias in react based frame works so the import can be either `import styles from "../../button/button.module.scss"` or `import styles from @styles/button.module.scss`, the tool should be able to handle it.
9.  A particular file can be imported at top of app tree usually named as app.(s)css or global.(s)css (refered as global style file here after). The classes in global style file can be used in any component without importing. usually these files contains shared classes, framework overrides etc.
10. The global style file classes and normal scss files are used in same way , that is without alias. E.g, `className='typography'`. To handle this the cli can use a flag called mode from user, if user passes --mode='global' it mean the current file to prune is imported once somewhere in app tree and used through out the application .
11. The .module.scss files might contain modifiers like `:global` or `:local` and plain html elements like `div`. The `:local` modifier is not a problem it will be in that particular file. But `:global` can be any class including component library (like mui) overrides, they should be kept.
12. If a component imports a .scss file instead of .module.scss file, for example `import '@styles/common/form.scss'`. The form.scss file is not a global style file but used without alias by multiple files, so the components that imports this file should be scanned for string literals instead of styles.someClassName. Note that if the same file is `@import` or `@use`d by global style file (like `global.scss`) all components inside the codebase should be scanned.
13. All the scss rules should be respected, like ampersand, mixins, extends, html elements etc. consider the following as non-exhaustive list of cases:
```scss
    .tier {
	    &__gold {
		    color: gold;
	    }
	    &__silver {
		    color: silver;
	    }
	    
	    @includes desktop() {
		    /* desktop styles here */
	    }
	    
	    @extends %commonTierStyles;
	    @extends .commonClass;
    }
    
    .button {
	    // resolves to .button .button__primary__icon {}
	    .#{&}__primary__icon {
		    /* icon styles */
	    }
	    
	    span {
		    display: inline-flex;
	    }
    }
```
14. The cli can be configured via config.json file too. Initially we can have:
	- mode: global / module. module is default
	- globalStylePath: location of global.scss or app.scss file. optional only used when pruning a file that is @use or @import or @forward.
	- out: output directory. optional defaults to inplace modification
	- alias: alias list. optional
	- in: the directory to scan for components. sometimes it's src. required
### Usage examples:
- The cli prunes a single file: sprune src/styles/button.module.scss
- The cli prunes multiple files: sprune src/styles/button.module.scss src/styles/carousel.module.scss
- The cli prunes global style file: sprune src/styles/global.scss --mode=global
- The cli prunes all the files in the given directory: sprune src/styles
- The cli outputs the prune file to given path: sprune src/styles/button.module.scss --out=src/pruned/button.module.scss (if file name is not provided we can append fileName-pruned-time.module.scss)
### MVP:
The MVP should be able to perform pruning on a single file, global mode and output directory configuration. The directory pruning and multiple files can be enhancements.
